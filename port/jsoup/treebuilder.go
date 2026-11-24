// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

// TreeBuilder + HtmlTreeBuilder, mirroring org/jsoup/parser/TreeBuilder.java and HtmlTreeBuilder.java.

type hState int

const (
	stInitial hState = iota
	stBeforeHtml
	stBeforeHead
	stInHead
	stAfterHead
	stInBody
	stInTable
	stInTableText
	stInCaption
	stInColumnGroup
	stInTableBody
	stInRow
	stInCell
	stInFrameset
	stAfterFrameset
	stAfterBody
	stAfterAfterBody
	stAfterAfterFrameset
	stText
	stInTemplate
	stForeignContent
)

const maxStackDepth = 512
const maxFormattingElements = 512
const maxUsedFormattingElements = 12
const maxStackScan = 24

type TreeBuilder struct {
	reader        *Reader
	tokeniser     *Tokeniser
	doc           *Node
	stack         []*Node
	currentToken  *Token
	parseComplete bool

	state                  hState
	originalState          hState
	headElement            *Node
	formElement            *Node
	formattingElements     []*Node // nil entry is a scope marker
	tmplInsertMode         []hState
	pendingTableCharacters []*Token
	framesetOk             bool
	fosterInserts          bool
	noscriptBoundary       *Node // active noscript island, nil when outside
	noscriptForm           *Node // formElement captured by the island
}

func newTreeBuilder(input string) *TreeBuilder {
	tb := &TreeBuilder{
		reader:     newReader(input),
		framesetOk: true,
	}
	tb.doc = newDocument()
	tb.tokeniser = newTokeniser(tb, tb.reader)
	tb.state = stInitial
	tb.currentToken = &Token{typ: TokStartTag}
	return tb
}

func (tb *TreeBuilder) runParser() {
	for tb.stepParser() {
	}
}

func (tb *TreeBuilder) stepParser() bool {
	if tb.parseComplete {
		return false
	}
	if tb.currentToken != nil && tb.currentToken.typ == TokEOF {
		if len(tb.stack) == 0 {
			tb.parseComplete = true
			return true
		}
		tb.pop()
		return true
	}
	tok := tb.readToken()
	tb.currentToken = tok
	tb.process(tok)
	tok.reset()
	return true
}

func (tb *TreeBuilder) readToken() *Token {
	if tb.noscriptBoundary == nil && tb.useCurrentOrForeignInsert(tb.tokeniser.charPending) {
		switch tb.state {
		case stInitial, stBeforeHtml, stBeforeHead, stInHead, stAfterHead,
			stInColumnGroup, stAfterBody, stAfterAfterBody, stAfterAfterFrameset:
			return tb.tokeniser.readWhitespace()
		}
	}
	return tb.tokeniser.read()
}

func (tb *TreeBuilder) process(tok *Token) bool {
	if tb.noscriptBoundary != nil && tb.state != stText {
		return tb.processNoscriptToken(tok)
	}
	if tb.useCurrentOrForeignInsert(tok) {
		return tb.processState(tok, tb.state)
	}
	return foreignContentProcess(tok, tb)
}

func (tb *TreeBuilder) processState(tok *Token, s hState) bool {
	return processInState(tok, tb, s)
}

func (tb *TreeBuilder) processStartTag(name string) bool {
	return tb.process(&Token{typ: TokStartTag, name: name, normalName: asciiLower(name)})
}

func (tb *TreeBuilder) processStartTagAttrs(name string, attrs *Attributes) bool {
	return tb.process(&Token{typ: TokStartTag, name: name, normalName: asciiLower(name), attrs: attrs})
}

func (tb *TreeBuilder) processEndTag(name string) bool {
	return tb.process(&Token{typ: TokEndTag, name: name, normalName: asciiLower(name)})
}

func (tb *TreeBuilder) pop() *Node {
	if len(tb.stack) == 0 {
		return nil
	}
	removed := tb.stack[len(tb.stack)-1]
	tb.stack = tb.stack[:len(tb.stack)-1]
	return removed
}

func (tb *TreeBuilder) push(el *Node) {
	tb.stack = append(tb.stack, el)
}

func (tb *TreeBuilder) enforceStackDepthLimit() {
	for len(tb.stack) >= maxStackDepth {
		trimmed := tb.pop()
		tb.onStackPrunedForDepth(trimmed)
	}
}

func (tb *TreeBuilder) onStackPrunedForDepth(el *Node) {
	if el == tb.headElement {
		tb.headElement = nil
	}
	if el == tb.formElement {
		tb.formElement = nil
	}
	tb.removeFromActiveFormattingElements(el)
	if el.nameIs("template") {
		tb.clearFormattingElementsToLastMarker()
		if len(tb.tmplInsertMode) > 0 {
			tb.popTemplateMode()
		}
		tb.resetInsertionMode()
	}
}

func (tb *TreeBuilder) currentElement() *Node {
	return tb.stack[len(tb.stack)-1]
}

func (tb *TreeBuilder) hasCurrentElement() bool { return len(tb.stack) > 0 }

func (tb *TreeBuilder) currentElOrDoc() *Node {
	if tb.hasCurrentElement() {
		return tb.currentElement()
	}
	return tb.doc
}

func (tb *TreeBuilder) currentElementIs(name string) bool {
	if !tb.hasCurrentElement() {
		return false
	}
	cur := tb.currentElement()
	return cur.normalName() == name && cur.tag.namespace == nsHTML
}

func (tb *TreeBuilder) getFromStack(name string) *Node {
	for i := len(tb.stack) - 1; i >= 0; i-- {
		next := tb.stack[i]
		if next.tag.namespace == nsHTML && next.normalName() == name {
			return next
		}
	}
	return nil
}

func (tb *TreeBuilder) removeFromStack(el *Node) bool {
	for i := len(tb.stack) - 1; i >= 0; i-- {
		if tb.stack[i] == el {
			tb.stack = append(tb.stack[:i], tb.stack[i+1:]...)
			return true
		}
	}
	return false
}

func (tb *TreeBuilder) onStackEl(el *Node) bool {
	for _, e := range tb.stack {
		if e == el {
			return true
		}
	}
	return false
}

func (tb *TreeBuilder) onStack(name string) bool {
	return tb.getFromStack(name) != nil
}

func (tb *TreeBuilder) popStackToClose(name string) *Node {
	var out *Node
	for i := len(tb.stack) - 1; i >= 0; i-- {
		el := tb.pop()
		if el.tag.namespace == nsHTML && el.normalName() == name {
			out = el
			break
		}
	}
	return out
}

func (tb *TreeBuilder) popStackToCloseAnyNamespace(name string) *Node {
	var out *Node
	for i := len(tb.stack) - 1; i >= 0; i-- {
		el := tb.pop()
		if el.normalName() == name {
			out = el
			break
		}
	}
	return out
}

func (tb *TreeBuilder) popStackToCloseNames(names []string) {
	for i := len(tb.stack) - 1; i >= 0; i-- {
		el := tb.pop()
		if el.tag.namespace == nsHTML && inList(el.normalName(), names) {
			break
		}
	}
}

func (tb *TreeBuilder) clearStackToContext(names []string) {
	for i := len(tb.stack) - 1; i >= 0; i-- {
		next := tb.stack[i]
		if next.tag.namespace == nsHTML && (inList(next.normalName(), names) || next.normalName() == "html") {
			break
		}
		tb.pop()
	}
}

func (tb *TreeBuilder) clearStackToTableContext() {
	tb.clearStackToContext([]string{"table", "template"})
}

func (tb *TreeBuilder) clearStackToTableBodyContext() {
	tb.clearStackToContext([]string{"tbody", "tfoot", "thead", "template"})
}

func (tb *TreeBuilder) clearStackToTableRowContext() {
	tb.clearStackToContext([]string{"tr", "template"})
}

func (tb *TreeBuilder) inSpecificScope(targetName string, boundaryOptions int) bool {
	for i := len(tb.stack) - 1; i >= 0; i-- {
		el := tb.stack[i]
		if el.tag.namespace == nsHTML && el.normalName() == targetName {
			return true
		}
		if el.tag.hasParserOption(boundaryOptions) {
			return false
		}
	}
	return false
}

func (tb *TreeBuilder) inScope(targetName string) bool {
	return tb.inSpecificScope(targetName, optScope)
}

func (tb *TreeBuilder) inScopeEl(target *Node) bool {
	for i := len(tb.stack) - 1; i >= 0; i-- {
		el := tb.stack[i]
		if el == target {
			return true
		}
		if el.tag.hasParserOption(optScope) {
			return false
		}
	}
	return false
}

func (tb *TreeBuilder) inListItemScope(targetName string) bool {
	return tb.inSpecificScope(targetName, optScope|optListScope)
}

func (tb *TreeBuilder) inButtonScope(targetName string) bool {
	return tb.inSpecificScope(targetName, optScope|optButtonScope)
}

func (tb *TreeBuilder) inTableScope(targetName string) bool {
	return tb.inSpecificScope(targetName, optTableScope)
}

func (tb *TreeBuilder) hasHeadingInScope() bool {
	headings := []string{"h1", "h2", "h3", "h4", "h5", "h6"}
	for i := len(tb.stack) - 1; i >= 0; i-- {
		el := tb.stack[i]
		if el.tag.namespace == nsHTML && inList(el.normalName(), headings) {
			return true
		}
		if el.tag.hasParserOption(optScope) {
			return false
		}
	}
	return false
}

func (tb *TreeBuilder) onStackNot(allowed []string) bool {
	for i := len(tb.stack) - 1; i >= 0; i-- {
		if !inList(tb.stack[i].normalName(), allowed) {
			return true
		}
	}
	return false
}

func (tb *TreeBuilder) generateImpliedEndTagsExclude(exclude string) {
	for tb.hasCurrentElement() && tb.currentElement().tag.hasParserOption(optImpliedEnd) {
		if exclude != "" && tb.currentElementIs(exclude) {
			break
		}
		tb.pop()
	}
}

func (tb *TreeBuilder) generateImpliedEndTags() {
	tb.generateImpliedEndTagsExclude("")
}

func (tb *TreeBuilder) generateImpliedEndTagsThorough() {
	for tb.hasCurrentElement() && tb.currentElement().tag.hasParserOption(optThoroughImpliedEnd) {
		tb.pop()
	}
}

func (tb *TreeBuilder) closeElement(name string) {
	tb.generateImpliedEndTagsExclude(name)
	tb.popStackToClose(name)
}

func isSpecial(el *Node) bool {
	return el.tag.hasParserOption(optSpecial)
}

// --- active formatting elements ---

func (tb *TreeBuilder) lastFormattingElement() *Node {
	if len(tb.formattingElements) == 0 {
		return nil
	}
	return tb.formattingElements[len(tb.formattingElements)-1]
}

func (tb *TreeBuilder) removeLastFormattingElement() *Node {
	if len(tb.formattingElements) == 0 {
		return nil
	}
	el := tb.formattingElements[len(tb.formattingElements)-1]
	tb.formattingElements = tb.formattingElements[:len(tb.formattingElements)-1]
	return el
}

func (tb *TreeBuilder) addFormattingElement(pos int, el *Node) {
	tb.formattingElements = append(tb.formattingElements, nil)
	copy(tb.formattingElements[pos+1:], tb.formattingElements[pos:])
	tb.formattingElements[pos] = el
	if len(tb.formattingElements) > maxFormattingElements {
		tb.formattingElements = tb.formattingElements[1:]
	}
}

func (tb *TreeBuilder) pushActiveFormattingElements(el *Node) {
	tb.checkActiveFormattingElements(el)
	tb.addFormattingElement(len(tb.formattingElements), el)
}

func (tb *TreeBuilder) isSameFormattingElement(a, b *Node) bool {
	return a.normalName() == b.normalName() && a.attrs.equals(b.attrs)
}

func (tb *TreeBuilder) checkActiveFormattingElements(el *Node) {
	numSeen := 0
	size := len(tb.formattingElements) - 1
	ceil := size - maxUsedFormattingElements
	if ceil < 0 {
		ceil = 0
	}
	for pos := size; pos >= ceil; pos-- {
		entry := tb.formattingElements[pos]
		if entry == nil {
			break
		}
		if tb.isSameFormattingElement(el, entry) {
			numSeen++
		}
		if numSeen == 3 {
			tb.formattingElements = append(tb.formattingElements[:pos], tb.formattingElements[pos+1:]...)
			break
		}
	}
}

func (tb *TreeBuilder) reconstructFormattingElements() {
	last := tb.lastFormattingElement()
	if last == nil || tb.onStackEl(last) {
		return
	}
	entry := last
	size := len(tb.formattingElements)
	ceil := size - maxUsedFormattingElements
	if ceil < 0 {
		ceil = 0
	}
	pos := size - 1
	skip := false
	for {
		if pos == ceil {
			skip = true
			break
		}
		pos--
		entry = tb.formattingElements[pos]
		if entry == nil || tb.onStackEl(entry) {
			break
		}
	}
	for {
		if !skip {
			pos++
			entry = tb.formattingElements[pos]
		}
		skip = false
		newEl := tb.recreateElement(entry)
		tb.doInsertElement(newEl)
		tb.formattingElements[pos] = newEl
		if pos == size-1 {
			break
		}
	}
}

func (tb *TreeBuilder) recreateElement(source *Node) *Node {
	return newElement(source.tag, source.attrs.clone())
}

func (tb *TreeBuilder) clearFormattingElementsToLastMarker() {
	for len(tb.formattingElements) > 0 {
		el := tb.removeLastFormattingElement()
		if el == nil {
			break
		}
	}
}

func (tb *TreeBuilder) removeFromActiveFormattingElements(el *Node) {
	for i := len(tb.formattingElements) - 1; i >= 0; i-- {
		if tb.formattingElements[i] == el {
			tb.formattingElements = append(tb.formattingElements[:i], tb.formattingElements[i+1:]...)
			break
		}
	}
}

func (tb *TreeBuilder) isInActiveFormattingElements(el *Node) bool {
	for _, e := range tb.formattingElements {
		if e == el {
			return true
		}
	}
	return false
}

func (tb *TreeBuilder) getActiveFormattingElement(name string) *Node {
	for i := len(tb.formattingElements) - 1; i >= 0; i-- {
		next := tb.formattingElements[i]
		if next == nil {
			break
		}
		if next.nameIs(name) {
			return next
		}
	}
	return nil
}

func (tb *TreeBuilder) replaceActiveFormattingElement(out, in *Node) {
	for i := len(tb.formattingElements) - 1; i >= 0; i-- {
		if tb.formattingElements[i] == out {
			tb.formattingElements[i] = in
			return
		}
	}
}

func (tb *TreeBuilder) replaceFormattingElement(out, in, bookmark *Node) {
	pos := -1
	for i := len(tb.formattingElements) - 1; i >= 0; i-- {
		if tb.formattingElements[i] == bookmark {
			pos = i
			break
		}
	}
	if pos == -1 {
		tb.removeFromActiveFormattingElements(out)
		tb.addFormattingElement(len(tb.formattingElements), in)
	} else if bookmark == out {
		tb.formattingElements[pos] = in
	} else {
		tb.removeFromActiveFormattingElements(out)
		bpos := -1
		for i := len(tb.formattingElements) - 1; i >= 0; i-- {
			if tb.formattingElements[i] == bookmark {
				bpos = i
				break
			}
		}
		tb.addFormattingElement(bpos+1, in)
	}
}

func (tb *TreeBuilder) insertMarkerToFormattingElements() {
	tb.addFormattingElement(len(tb.formattingElements), nil)
}

// --- template modes ---

func (tb *TreeBuilder) pushTemplateMode(s hState) { tb.tmplInsertMode = append(tb.tmplInsertMode, s) }

func (tb *TreeBuilder) popTemplateMode() hState {
	if len(tb.tmplInsertMode) == 0 {
		return stInitial
	}
	s := tb.tmplInsertMode[len(tb.tmplInsertMode)-1]
	tb.tmplInsertMode = tb.tmplInsertMode[:len(tb.tmplInsertMode)-1]
	return s
}

func (tb *TreeBuilder) templateModeSize() int { return len(tb.tmplInsertMode) }

func (tb *TreeBuilder) currentTemplateMode() hState {
	if len(tb.tmplInsertMode) == 0 {
		return stInitial
	}
	return tb.tmplInsertMode[len(tb.tmplInsertMode)-1]
}

// --- insertion ---

func (tb *TreeBuilder) createElementFor(startTag *Token) *Node {
	el := newElement(tagFor(startTag.name, startTag.normalName, nsHTML), startTag.attrs)
	return el
}

func (tb *TreeBuilder) insertElementFor(startTag *Token) *Node {
	el := tb.createElementFor(startTag)
	tb.doInsertElement(el)

	if startTag.selfClosing {
		tag := el.tag
		tag.options |= tagSeenSelfClose
		if tag.isEmpty() {
			// handled below
		} else if tag.isKnownTag() && tag.isSelfClosing() {
			tb.tokeniser.transition(stData)
			tb.tokeniser.emitToken(&Token{typ: TokEndTag, name: el.tag.tagName, normalName: el.normalName()})
		}
	}

	if el.tag.isEmpty() {
		tb.pop()
	}
	return el
}

func (tb *TreeBuilder) insertEmptyElementFor(startTag *Token) *Node {
	el := tb.createElementFor(startTag)
	tb.doInsertElement(el)
	tb.pop()
	return el
}

func (tb *TreeBuilder) insertForeignElementFor(startTag *Token, namespace string) *Node {
	// HtmlTreeBuilder.insertForeignElementFor: use the defined SVG case, then
	// normalize attribute names for the namespace before creating the element.
	startTag.name = foreignTagName(startTag.name, namespace)
	normalizeForeignAttributes(startTag.attrs, namespace)
	el := newElement(tagFor(startTag.name, startTag.normalName, namespace), startTag.attrs)
	tb.doInsertElement(el)
	if startTag.selfClosing {
		el.tag.options |= tagSeenSelfClose
		tb.pop()
	}
	return el
}

func (tb *TreeBuilder) insertFormElement(startTag *Token, onStack bool) *Node {
	el := tb.createElementFor(startTag)
	if !tb.isParsingTemplateContents() {
		tb.formElement = el
	}
	tb.doInsertElement(el)
	if !onStack {
		tb.pop()
	}
	return el
}

func (tb *TreeBuilder) isParsingTemplateContents() bool {
	return tb.onStack("template")
}

func (tb *TreeBuilder) doInsertElement(el *Node) {
	tb.enforceStackDepthLimit()
	tb.insertNode(el, tb.currentElOrDoc())
	tb.push(el)
}

var inTableFoster = []string{"table", "tbody", "tfoot", "thead", "tr"}

func (tb *TreeBuilder) insertNode(node, target *Node) {
	if tb.fosterInserts && target.tag.namespace == nsHTML && inList(target.normalName(), inTableFoster) {
		tb.insertInFosterParent(node)
	} else {
		target.appendChild(node)
	}
}

func (tb *TreeBuilder) insertInFosterParent(node *Node) {
	for pos := len(tb.stack) - 1; pos >= 0; pos-- {
		el := tb.stack[pos]
		if el.tag.namespace == nsHTML && el.normalName() == "template" {
			el.appendChild(node)
			return
		}
		if el.tag.namespace == nsHTML && el.normalName() == "table" {
			parent := el.parent
			if parent != nil {
				el.before(node)
			} else if pos > 0 {
				tb.stack[pos-1].appendChild(node)
			}
			return
		}
	}
	if len(tb.stack) > 0 {
		tb.stack[0].appendChild(node)
	}
}

func (tb *TreeBuilder) insertAdopted(node *Node, target *Node) {
	if tb.fosterInserts && target.tag.namespace == nsHTML && inList(target.normalName(), inTableFoster) {
		for pos := len(tb.stack) - 1; pos >= 0; pos-- {
			el := tb.stack[pos]
			if el.tag.namespace == nsHTML && el.normalName() == "template" {
				insertAdoptedInto(node, el, nil)
				return
			}
			if el.tag.namespace == nsHTML && el.normalName() == "table" {
				parent := el.parent
				if parent != nil {
					insertAdoptedInto(node, parent, el)
				} else if pos > 0 {
					insertAdoptedInto(node, tb.stack[pos-1], nil)
				}
				return
			}
		}
		if len(tb.stack) > 0 {
			target = tb.stack[0]
		}
	}
	insertAdoptedInto(node, target, nil)
}

func insertAdoptedInto(node, parent, before *Node) {
	if node.parent != nil {
		node.remove()
	}
	if node.parent != nil || (before != nil && before.parent != parent) {
		return
	}
	if parent.kind == nkDocument && len(parent.children) != 0 {
		return
	}
	for ancestor := parent; ancestor != nil; ancestor = ancestor.parent {
		if ancestor == node {
			return
		}
	}
	if before == nil {
		parent.appendChild(node)
	} else {
		before.before(node)
	}
}

func (tb *TreeBuilder) insertCommentNode(tok *Token) {
	tb.insertCommentNodeTo(tok, tb.currentElOrDoc())
}

func (tb *TreeBuilder) insertCommentNodeTo(tok *Token, target *Node) {
	var node *Node
	if tok.isPI {
		node = &Node{kind: nkPI, target: tok.target, value: tok.data}
	} else {
		node = newComment(tok.data)
	}
	target.appendChild(node)
}

func (tb *TreeBuilder) insertCharacterNode(tok *Token) {
	tb.insertCharacterNodeReplace(tok, false)
}

func (tb *TreeBuilder) insertCharacterNodeReplace(tok *Token, replace bool) {
	tok.normalizeNulls(replace)
	if tok.data == "" {
		return
	}
	target := tb.currentElOrDoc()
	node := tb.createCharacterNode(tok, target)
	tb.insertNode(node, target)
}

func (tb *TreeBuilder) insertCharacterToElement(tok *Token, el *Node) {
	target := el
	node := tb.createCharacterNode(tok, target)
	target.appendChild(node)
}

func (tb *TreeBuilder) createCharacterNode(tok *Token, target *Node) *Node {
	if target.tag != nil && target.tag.is(tagData) {
		return newData(tok.data)
	}
	return newText(tok.data)
}

func (tb *TreeBuilder) processWithFosterInserts(tok *Token) {
	previous := tb.fosterInserts
	tb.fosterInserts = true
	tb.processState(tok, stInBody)
	tb.fosterInserts = previous
}

func (tb *TreeBuilder) maybeSetBaseUri(base *Node) {
	// base URI is not observable through the stdio boundary
}

func (tb *TreeBuilder) error(msg string) {}

// resetInsertionMode mirrors HtmlTreeBuilder.resetInsertionMode (no fragment parsing).
func (tb *TreeBuilder) resetInsertionMode() bool {
	orig := tb.state
	if len(tb.stack) == 0 {
		tb.state = stInBody
	}
loop:
	for pos := len(tb.stack) - 1; pos >= 0; pos-- {
		last := pos == 0
		node := tb.stack[pos]
		name := ""
		if node != nil && node.tag.namespace == nsHTML {
			name = node.normalName()
		}
		switch name {
		case "td", "th":
			if !last {
				tb.state = stInCell
				break loop
			}
		case "tr":
			tb.state = stInRow
			break loop
		case "tbody", "thead", "tfoot":
			tb.state = stInTableBody
			break loop
		case "caption":
			tb.state = stInCaption
			break loop
		case "colgroup":
			tb.state = stInColumnGroup
			break loop
		case "table":
			tb.state = stInTable
			break loop
		case "template":
			tb.state = tb.currentTemplateMode()
			break loop
		case "head":
			if !last {
				tb.state = stInHead
				break loop
			}
		case "body":
			tb.state = stInBody
			break loop
		case "frameset":
			tb.state = stInFrameset
			break loop
		case "html":
			if tb.headElement == nil {
				tb.state = stBeforeHead
			} else {
				tb.state = stAfterHead
			}
			break loop
		}
		if last {
			tb.state = stInBody
			break
		}
	}
	return tb.state != orig
}

func (tb *TreeBuilder) resetBody() {
	if !tb.onStack("body") {
		if body := tb.doc.findBody(); body != nil {
			tb.stack = append(tb.stack, body)
		}
	}
	tb.state = stInBody
}

// useCurrentOrForeignInsert mirrors HtmlTreeBuilder.useCurrentOrForeignInsert
// (HtmlTreeBuilder.java:257-294): it chooses between HTML tree construction and
// the foreign-content insertion mode.
func (tb *TreeBuilder) useCurrentOrForeignInsert(tok *Token) bool {
	// Fragment parsing is not ported, so the adjusted current node is the
	// current node (HtmlTreeBuilder.java:692-695).
	if len(tb.stack) == 0 {
		return true
	}
	el := tb.currentElement()
	ns := el.tag.namespace
	if ns == nsHTML {
		return true
	}

	// MathML text integration point: a start tag other than mglyph/malignmark,
	// or a character token, is processed as HTML (HtmlTreeBuilder.java:271-278).
	if isMathmlTextIntegration(el) {
		if tok.isStartTag() && tok.normalName != "mglyph" && tok.normalName != "malignmark" {
			return true
		}
		if tok.isCharacter() {
			return true
		}
	}

	// A MathML annotation-xml element accepts an svg start tag
	// (HtmlTreeBuilder.java:279-284).
	if ns == nsMathML && el.nameIs("annotation-xml") && tok.isStartTag() && tok.normalName == "svg" {
		return true
	}

	// An HTML integration point accepts a start tag or a character token
	// (HtmlTreeBuilder.java:286-290).
	if isHtmlIntegration(el) && (tok.isStartTag() || tok.isCharacter()) {
		return true
	}

	return tok.isEOF()
}

// isMathmlTextIntegration mirrors HtmlTreeBuilder.isMathmlTextIntegration
// (HtmlTreeBuilder.java:296-307).
func isMathmlTextIntegration(el *Node) bool {
	if el.tag == nil || el.tag.namespace != nsMathML {
		return false
	}
	switch el.normalName() {
	case "mi", "mn", "mo", "ms", "mtext":
		return true
	}
	return false
}

// isHtmlIntegration mirrors HtmlTreeBuilder.isHtmlIntegration
// (HtmlTreeBuilder.java:309-341).
func isHtmlIntegration(el *Node) bool {
	if el.tag == nil {
		return false
	}
	if el.tag.namespace == nsMathML && el.nameIs("annotation-xml") {
		encoding := asciiLower(el.attr("encoding"))
		if encoding == "text/html" || encoding == "application/xhtml+xml" {
			return true
		}
	}
	// case-sensitive hit on foreignObject (HtmlTreeBuilder.java:339-340)
	if el.tag.namespace != nsSVG {
		return false
	}
	switch el.tag.tagName {
	case "desc", "foreignObject", "title":
		return true
	}
	return false
}
