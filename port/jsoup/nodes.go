// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "strings"

type NodeKind int

const (
	nkDocument NodeKind = iota
	nkElement
	nkText
	nkData
	nkComment
	nkDoctype
	nkPI
	nkCData
	nkXmlDecl
)

type QuirksMode int

const (
	quirksNoQuirks QuirksMode = iota
	quirksQuirks
	quirksLimitedQuirks
)

// Node is the DOM node, in the shape the serializer needs.
type Node struct {
	kind     NodeKind
	tag      *Tag
	attrs    *Attributes
	children []*Node
	parent   *Node

	value  string // text / data / comment value / PI data / declaration name
	target string // PI target

	// XmlDeclaration: value holds the declaration name; isDeclaration says
	// whether it is a <!markup> declaration rather than a <?xml?> one.
	isDeclaration bool

	// doctype
	dtName            string
	dtPubSysKey       string
	dtPublicID        string
	dtSystemID        string
	dtInternalSubset  string
	hasName           bool
	hasPubSysKey      bool
	hasPublicID       bool
	hasSystemID       bool
	hasInternalSubset bool

	quirks QuirksMode
}

func newDocument() *Node { return &Node{kind: nkDocument, quirks: quirksNoQuirks} }

func newElement(tag *Tag, attrs *Attributes) *Node {
	if attrs == nil {
		attrs = &Attributes{}
	}
	if tag.namespace == nsHTML {
		attrs.normalize()
		attrs.deduplicate()
	}
	return &Node{kind: nkElement, tag: tag, attrs: attrs}
}

func newText(s string) *Node    { return &Node{kind: nkText, value: s} }
func newData(s string) *Node    { return &Node{kind: nkData, value: s} }
func newComment(s string) *Node { return &Node{kind: nkComment, value: s} }
func newCData(s string) *Node   { return &Node{kind: nkCData, value: s} }

func (n *Node) normalName() string {
	if n.tag == nil {
		return ""
	}
	return n.tag.normalName
}

func (n *Node) nameIs(name string) bool {
	return n.kind == nkElement && n.tag.normalName == name
}

func (n *Node) isElement() bool { return n.kind == nkElement }

func (n *Node) childCount() int { return len(n.children) }

func (n *Node) firstChild() *Node {
	if len(n.children) == 0 {
		return nil
	}
	return n.children[0]
}

func (n *Node) appendChild(child *Node) {
	if child.parent != nil {
		child.parent.removeChild(child)
	}
	child.parent = n
	n.children = append(n.children, child)
}

func (n *Node) removeChild(child *Node) {
	for i, c := range n.children {
		if c == child {
			n.children = append(n.children[:i], n.children[i+1:]...)
			child.parent = nil
			return
		}
	}
}

func (n *Node) remove() {
	if n.parent != nil {
		n.parent.removeChild(n)
	}
}

// before inserts node before this node in its parent.
func (n *Node) before(node *Node) {
	parent := n.parent
	if parent == nil {
		return
	}
	if node.parent == parent {
		node.remove()
	}
	idx := 0
	for i, c := range parent.children {
		if c == n {
			idx = i
			break
		}
	}
	parent.insertChild(idx, node)
}

func (n *Node) insertChild(idx int, child *Node) {
	if child.parent != nil {
		child.parent.removeChild(child)
	}
	child.parent = n
	n.children = append(n.children, nil)
	copy(n.children[idx+1:], n.children[idx:])
	n.children[idx] = child
}

func (n *Node) hasAttr(key string) bool {
	if n.attrs == nil {
		return false
	}
	return n.attrs.hasKeyIgnoreCase(key)
}

func (n *Node) attr(key string) string {
	if n.attrs == nil {
		return ""
	}
	if v, ok := n.attrs.getIgnoreCase(key); ok {
		return v
	}
	return ""
}

func (n *Node) appendChildren(nodes []*Node) {
	for _, c := range nodes {
		n.appendChild(c)
	}
}

// body returns the first body element in the document.
func (n *Node) findBody() *Node {
	if n.nameIs("body") {
		return n
	}
	for _, c := range n.children {
		if found := c.findBody(); found != nil {
			return found
		}
	}
	return nil
}

// outerHTML serializes with prettyPrint(false) and HTML syntax.
func outerHTML(root *Node) string {
	var sb strings.Builder
	writeNode(&sb, root)
	return sb.String()
}

func writeNode(sb *strings.Builder, n *Node) {
	switch n.kind {
	case nkDocument:
		for _, c := range n.children {
			writeNode(sb, c)
		}
	case nkElement:
		writeElementStart(sb, n)
		if n.tag.namespace == nsHTML && n.tag.isEmpty() {
			return // void: children are never printed
		}
		if len(n.children) == 0 {
			return // start tag already wrote "</tag>"
		}
		for _, c := range n.children {
			writeNode(sb, c)
		}
		sb.WriteString("</")
		sb.WriteString(n.tag.tagName)
		sb.WriteByte('>')
	case nkText:
		escapeHTML(sb, n.value, escForText)
	case nkCData:
		sb.WriteString("<![CDATA[")
		sb.WriteString(n.value)
		sb.WriteString("]]>")
	case nkData:
		sb.WriteString(n.value)
	case nkComment:
		sb.WriteString("<!--")
		sb.WriteString(n.value)
		sb.WriteString("-->")
	case nkPI:
		// ProcessingInstruction.outerHtmlHead: the space is always written in
		// HTML syntax, even when the instruction has no data.
		sb.WriteString("<?")
		sb.WriteString(n.target)
		sb.WriteByte(' ')
		sb.WriteString(n.value)
		sb.WriteString("?>")
	case nkDoctype:
		writeDoctype(sb, n)
	}
}

// outerHTMLXML serializes with prettyPrint(false) and XML syntax, per the Xml
// driver's outputSettings().prettyPrint(false).syntax(Syntax.xml).
func outerHTMLXML(root *Node) string {
	var sb strings.Builder
	writeNodeXML(&sb, root)
	return sb.String()
}

func writeNodeXML(sb *strings.Builder, n *Node) {
	switch n.kind {
	case nkDocument:
		for _, c := range n.children {
			writeNodeXML(sb, c)
		}
	case nkElement:
		name := getValidKeyXML(n.tag.tagName)
		sb.WriteByte('<')
		sb.WriteString(name)
		n.attrs.xml(sb)
		if len(n.children) == 0 {
			// Element.outerHtmlHead XML branch: self close only when SeenSelfClose
			// or a known empty/self-closing tag; the XML builder knows no tags.
			if n.tag.is(tagSeenSelfClose) || (n.tag.isKnownTag() && (n.tag.isEmpty() || n.tag.isSelfClosing())) {
				sb.WriteString(" />")
			} else {
				sb.WriteString("></")
				sb.WriteString(name)
				sb.WriteByte('>')
			}
			return
		}
		sb.WriteByte('>')
		for _, c := range n.children {
			writeNodeXML(sb, c)
		}
		sb.WriteString("</")
		sb.WriteString(name)
		sb.WriteByte('>')
	case nkText:
		escapeXML(sb, n.value, escForText)
	case nkCData:
		sb.WriteString("<![CDATA[")
		sb.WriteString(n.value)
		sb.WriteString("]]>")
	case nkData:
		// DataNode.outerHtmlHead XML branch
		if !strings.Contains(n.value, "<![CDATA[") {
			switch {
			case n.parent != nil && n.parent.tag != nil && n.parent.tag.normalName == "script":
				sb.WriteString("//<![CDATA[\n")
				sb.WriteString(n.value)
				sb.WriteString("\n//]]>")
			case n.parent != nil && n.parent.tag != nil && n.parent.tag.normalName == "style":
				sb.WriteString("/*<![CDATA[*/\n")
				sb.WriteString(n.value)
				sb.WriteString("\n/*]]>*/")
			default:
				sb.WriteString("<![CDATA[")
				sb.WriteString(n.value)
				sb.WriteString("]]>")
			}
		} else {
			sb.WriteString(n.value)
		}
	case nkComment:
		sb.WriteString("<!--")
		sb.WriteString(n.value)
		sb.WriteString("-->")
	case nkPI:
		// ProcessingInstruction.outerHtmlHead: XML omits the space for empty data
		sb.WriteString("<?")
		sb.WriteString(n.target)
		if n.value != "" {
			sb.WriteByte(' ')
			sb.WriteString(n.value)
		}
		sb.WriteString("?>")
	case nkXmlDecl:
		writeXmlDeclaration(sb, n)
	case nkDoctype:
		writeDoctypeXML(sb, n)
	}
}

// writeXmlDeclaration mirrors XmlDeclaration.outerHtmlHead: declaration values
// come from the attributes, and empty values are skipped.
func writeXmlDeclaration(sb *strings.Builder, n *Node) {
	sb.WriteByte('<')
	if n.isDeclaration {
		sb.WriteByte('!')
	} else {
		sb.WriteByte('?')
	}
	sb.WriteString(n.value)
	if n.attrs != nil {
		for _, attr := range n.attrs.list {
			sb.WriteByte(' ')
			sb.WriteString(attr.key)
			if attr.val != "" {
				sb.WriteString("=\"")
				escapeXML(sb, attr.val, escForAttribute)
				sb.WriteByte('"')
			}
		}
	}
	if !n.isDeclaration {
		sb.WriteByte('?')
	}
	sb.WriteByte('>')
}

// writeDoctypeXML mirrors DocumentType.outerHtmlHead: the XML doctype always
// uses the uppercase keyword and re-emits the internal subset verbatim.
func writeDoctypeXML(sb *strings.Builder, n *Node) {
	sb.WriteString("<!DOCTYPE")
	if n.hasName {
		sb.WriteByte(' ')
		sb.WriteString(n.dtName)
	}
	if n.hasPubSysKey {
		sb.WriteByte(' ')
		sb.WriteString(n.dtPubSysKey)
	}
	if n.hasPublicID {
		sb.WriteString(" \"")
		sb.WriteString(n.dtPublicID)
		sb.WriteByte('"')
	}
	if n.hasSystemID {
		quote := byte('"')
		if strings.Contains(n.dtSystemID, "\"") {
			quote = '\''
		}
		sb.WriteByte(' ')
		sb.WriteByte(quote)
		sb.WriteString(n.dtSystemID)
		sb.WriteByte(quote)
	}
	if n.hasInternalSubset {
		sb.WriteString(" [")
		sb.WriteString(n.dtInternalSubset)
		sb.WriteByte(']')
	}
	sb.WriteByte('>')
}

func writeElementStart(sb *strings.Builder, n *Node) {
	sb.WriteByte('<')
	sb.WriteString(n.tag.tagName)
	n.attrs.html(sb)
	htmlVoid := n.tag.namespace == nsHTML && n.tag.isEmpty()
	if len(n.children) == 0 || htmlVoid {
		xmlMode := n.tag.namespace != nsHTML
		if xmlMode && n.tag.is(tagSeenSelfClose) {
			sb.WriteString(" />")
			return
		}
		if htmlVoid {
			sb.WriteByte('>')
			return
		}
		sb.WriteString("></")
		sb.WriteString(n.tag.tagName)
		sb.WriteByte('>')
		return
	}
	sb.WriteByte('>')
	// HTML consumes one initial newline in pre / listing / textarea; supply LF so the
	// preserved LF in the text survives a reparse (Printer.addHead).
	if n.tag.namespace == nsHTML && inList(n.tag.normalName, []string{"pre", "listing", "textarea"}) {
		if len(n.children) > 0 && n.children[0].kind == nkText {
			v := n.children[0].value
			if strings.HasPrefix(v, "\n") || strings.HasPrefix(v, "\r") {
				sb.WriteByte('\n')
			}
		}
	}
}

func writeDoctype(sb *strings.Builder, n *Node) {
	if !n.hasPublicID && !n.hasSystemID {
		sb.WriteString("<!doctype")
	} else {
		sb.WriteString("<!DOCTYPE")
	}
	if n.hasName {
		sb.WriteByte(' ')
		sb.WriteString(n.dtName)
	}
	if n.hasPubSysKey {
		sb.WriteByte(' ')
		sb.WriteString(n.dtPubSysKey)
	}
	if n.hasPublicID {
		sb.WriteString(" \"")
		sb.WriteString(n.dtPublicID)
		sb.WriteByte('"')
	}
	if n.hasSystemID {
		quote := byte('"')
		if strings.Contains(n.dtSystemID, "\"") {
			quote = '\''
		}
		sb.WriteByte(' ')
		sb.WriteByte(quote)
		sb.WriteString(n.dtSystemID)
		sb.WriteByte(quote)
	}
	if n.hasInternalSubset {
		sb.WriteString(" [")
		sb.WriteString(n.dtInternalSubset)
		sb.WriteByte(']')
	}
	sb.WriteByte('>')
}
