// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "strings"

// XML tree building: XmlTreeBuilder.java, plus the NamespaceBindings it owns.
// The HTML state machine in treebuilder.go is not involved: XML has no implied
// tags and no foreign-content rules.

const nsXML = "http://www.w3.org/XML/1998/namespace"

const xmlMaxDepth = 512

// namespaceBindings mirrors org/jsoup/internal/NamespaceBindings: prefix
// bindings tracked across nested scopes, with a scope marker on the change
// stack. Bindings are used to resolve element namespaces; serialization does
// not rewrite prefixes.
type namespaceBindings struct {
	bindings map[string]string
	changes  []namespaceChange // push/pop order: last element is the top
}

type namespaceChange struct {
	prefix        string
	previousValue string
	hadPrevious   bool
	isScopeMarker bool
}

func newNamespaceBindings() *namespaceBindings {
	return &namespaceBindings{bindings: make(map[string]string)}
}

func (nb *namespaceBindings) clear() {
	nb.bindings = make(map[string]string)
	nb.changes = nil
}

func (nb *namespaceBindings) pushScope() {
	nb.changes = append(nb.changes, namespaceChange{isScopeMarker: true})
}

func (nb *namespaceBindings) popScope() {
	for len(nb.changes) > 0 {
		change := nb.changes[len(nb.changes)-1]
		nb.changes = nb.changes[:len(nb.changes)-1]
		if change.isScopeMarker {
			return
		}
		if change.hadPrevious {
			nb.bindings[change.prefix] = change.previousValue
		} else {
			delete(nb.bindings, change.prefix)
		}
	}
}

func (nb *namespaceBindings) put(prefix, namespace string) {
	previous, had := nb.bindings[prefix]
	nb.changes = append(nb.changes, namespaceChange{prefix: prefix, previousValue: previous, hadPrevious: had})
	nb.bindings[prefix] = namespace
}

func (nb *namespaceBindings) get(prefix string) (string, bool) {
	v, ok := nb.bindings[prefix]
	return v, ok
}

// applyDeclarations binds xmlns and xmlns:prefix declarations found in attrs.
func (nb *namespaceBindings) applyDeclarations(attrs *Attributes) {
	if attrs == nil {
		return
	}
	for _, attr := range attrs.list {
		key := attr.key
		if key == "xmlns" {
			nb.put("", attr.val)
		} else if strings.HasPrefix(key, "xmlns:") {
			nb.put(key[len("xmlns:"):], attr.val)
		}
	}
}

func (nb *namespaceBindings) bindingCount() int { return len(nb.bindings) }
func (nb *namespaceBindings) changeCount() int  { return len(nb.changes) }

// isNamespaceDeclaration mirrors NamespaceBindings.isDeclaration.
func isNamespaceDeclaration(key string) bool {
	return key == "xmlns" || strings.HasPrefix(key, "xmlns:")
}

// xmlTreeBuilder mirrors org/jsoup/parser/XmlTreeBuilder.
type xmlTreeBuilder struct {
	reader    *Reader
	tokeniser *Tokeniser
	doc       *Node
	stack     []*Node
	bindings  *namespaceBindings
}

func newXMLTreeBuilder(input string) *xmlTreeBuilder {
	tb := &xmlTreeBuilder{
		reader:   newReader(input),
		doc:      newDocument(),
		bindings: newNamespaceBindings(),
	}
	tb.tokeniser = newXMLTokeniser(tb.reader)
	tb.bindings.clear()
	tb.bindings.put("xml", nsXML)
	tb.bindings.put("", nsXML)
	return tb
}

func (tb *xmlTreeBuilder) runParser() {
	for {
		tok := tb.tokeniser.read()
		if tok.typ == TokEOF {
			return
		}
		tb.process(tok)
		tok.reset()
	}
}

func (tb *xmlTreeBuilder) process(tok *Token) {
	switch tok.typ {
	case TokStartTag:
		tb.insertElementFor(tok)
	case TokEndTag:
		tb.popStackToClose(tok.name)
	case TokComment:
		tb.insertCommentFor(tok)
	case TokCharacter:
		tb.insertCharacterFor(tok)
	case TokDoctype:
		tb.insertDoctypeFor(tok)
	case TokXmlDecl:
		tb.insertXmlDeclarationFor(tok)
	}
}

func (tb *xmlTreeBuilder) currentElOrDoc() *Node {
	if len(tb.stack) > 0 {
		return tb.stack[len(tb.stack)-1]
	}
	return tb.doc
}

func (tb *xmlTreeBuilder) push(el *Node) { tb.stack = append(tb.stack, el) }

func (tb *xmlTreeBuilder) pop() *Node {
	tb.bindings.popScope()
	last := len(tb.stack) - 1
	el := tb.stack[last]
	tb.stack = tb.stack[:last]
	return el
}

func (tb *xmlTreeBuilder) enforceStackDepthLimit() {
	for len(tb.stack) >= xmlMaxDepth {
		tb.pop()
	}
}

// resolveNamespace mirrors XmlTreeBuilder.resolveNamespace: the default
// binding, unless the tag name carries a bound prefix.
func (tb *xmlTreeBuilder) resolveNamespace(tagName string) string {
	ns, _ := tb.bindings.get("")
	if pos := strings.IndexByte(tagName, ':'); pos > 0 {
		if bound, ok := tb.bindings.get(tagName[:pos]); ok {
			ns = bound
		}
	}
	return ns
}

func (tb *xmlTreeBuilder) insertElementFor(startTag *Token) {
	attrs := startTag.attrs
	if attrs != nil {
		deduplicateExact(attrs)
	}

	tb.enforceStackDepthLimit()
	tb.bindings.pushScope()
	if attrs != nil {
		tb.bindings.applyDeclarations(attrs)
	}

	tagName := startTag.name
	ns := tb.resolveNamespace(tagName)
	tag := tagForXML(tagName, startTag.normalName, ns)
	el := newElement(tag, attrs)
	tb.currentElOrDoc().appendChild(el)
	tb.push(el)

	if startTag.selfClosing {
		tag.options |= tagSeenSelfClose
		tb.pop()
	} else if tag.isEmpty() {
		tb.pop()
	}
}

func (tb *xmlTreeBuilder) popStackToClose(name string) {
	firstFound := -1
	for pos := len(tb.stack) - 1; pos >= 0; pos-- {
		if tb.stack[pos].tag.tagName == name {
			firstFound = pos
			break
		}
	}
	if firstFound < 0 {
		return
	}
	for pos := len(tb.stack) - 1; pos >= firstFound; pos-- {
		tb.pop()
	}
}

func (tb *xmlTreeBuilder) insertLeafNode(node *Node) {
	tb.currentElOrDoc().appendChild(node)
}

func (tb *xmlTreeBuilder) insertCommentFor(tok *Token) {
	var node *Node
	if tok.isPI {
		node = &Node{kind: nkPI, target: tok.target, value: tok.data}
	} else {
		node = newComment(tok.data)
	}
	tb.insertLeafNode(node)
}

func (tb *xmlTreeBuilder) insertCharacterFor(tok *Token) {
	data := tok.data
	var node *Node
	switch {
	case tok.isCData:
		node = newCData(data)
	case tb.currentElOrDoc().tag != nil && tb.currentElOrDoc().tag.is(tagData):
		node = newData(data)
	default:
		node = newText(data)
	}
	tb.insertLeafNode(node)
}

func (tb *xmlTreeBuilder) insertDoctypeFor(tok *Token) {
	node := &Node{kind: nkDoctype, dtName: tok.name}
	node.hasName = true
	if tok.hasPubSysKey {
		node.dtPubSysKey = tok.pubSysKey
		node.hasPubSysKey = true
	}
	// DocumentType emits an identifier only when it is non-blank (its has()).
	if !isBlank(tok.publicID) {
		node.dtPublicID = tok.publicID
		node.hasPublicID = true
	}
	if !isBlank(tok.systemID) {
		node.dtSystemID = tok.systemID
		node.hasSystemID = true
	}
	if tok.sawInternalSubset {
		node.dtInternalSubset = tok.internalSubset
		node.hasInternalSubset = true
	}
	tb.insertLeafNode(node)
}

func (tb *xmlTreeBuilder) insertXmlDeclarationFor(tok *Token) {
	node := &Node{kind: nkXmlDecl, value: tok.name, isDeclaration: tok.isDeclaration, attrs: tok.attrs}
	tb.insertLeafNode(node)
}

// tagForXML mirrors TreeBuilder.tagFor against XmlTreeBuilder's empty TagSet:
// every tag is new, case preserved, with the resolved namespace.
func tagForXML(tagName, normalName, namespace string) *Tag {
	if normalName == "" {
		normalName = asciiLower(tagName)
	}
	return &Tag{namespace: namespace, tagName: tagName, normalName: normalName}
}

// deduplicateExact mirrors Attributes.deduplicate(ParseSettings.preserveCase):
// exact-key comparison, first occurrence wins.
func deduplicateExact(attrs *Attributes) {
	for i := 0; i < len(attrs.list); i++ {
		keyI := attrs.list[i].key
		for j := i + 1; j < len(attrs.list); j++ {
			if keyI == attrs.list[j].key {
				attrs.list = append(attrs.list[:j], attrs.list[j+1:]...)
				j--
			}
		}
	}
}

// parseXML parses an XML input and serialises it as XML, mirroring the
// Xml driver: Parser.xmlParser(), outerHtml(), prettyPrint(false), syntax xml.
func parseXML(raw []byte) string {
	tb := newXMLTreeBuilder(decodeUTF8(raw))
	tb.runParser()
	return outerHTMLXML(tb.doc)
}
