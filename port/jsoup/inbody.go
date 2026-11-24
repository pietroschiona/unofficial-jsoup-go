// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

func inBodyProcess(t *Token, tb *TreeBuilder) bool {
	switch t.typ {
	case TokCharacter:
		t.normalizeNulls(false)
		if t.data == "" {
			return true
		}
		disableFrameset := tb.framesetOk && !isBlank(t.data)
		tb.reconstructFormattingElements()
		tb.insertCharacterNode(t)
		if disableFrameset {
			tb.framesetOk = false
		}
	case TokComment:
		tb.insertCommentNode(t)
	case TokDoctype:
		tb.error("doctype in body")
		return false
	case TokStartTag:
		return inBodyStartTag(t, tb)
	case TokEndTag:
		return inBodyEndTag(t, tb)
	case TokEOF:
		if tb.templateModeSize() > 0 {
			return tb.processState(t, stInTemplate)
		}
	}
	return true
}

func mergeAttributes(source *Token, dest *Node) {
	if source.attrs == nil {
		return
	}
	if dest.attrs == nil {
		dest.attrs = &Attributes{}
	}
	for _, at := range source.attrs.list {
		if dest.attrs.size() >= 512 {
			break
		}
		if !dest.attrs.hasKey(at.key) {
			// Attributes.put(Attribute) reads the value through checkNotNull: a null value becomes ""
			dest.attrs.add(at.key, at.val, true)
		}
	}
}

func inBodyStartTag(t *Token, tb *TreeBuilder) bool {
	name := t.normalName
	switch name {
	case "a":
		if tb.getActiveFormattingElement("a") != nil {
			tb.processEndTag("a")
			if remainingA := tb.getFromStack("a"); remainingA != nil {
				tb.removeFromActiveFormattingElements(remainingA)
				tb.removeFromStack(remainingA)
			}
		}
		tb.reconstructFormattingElements()
		el := tb.insertElementFor(t)
		tb.pushActiveFormattingElements(el)
	case "span":
		tb.reconstructFormattingElements()
		tb.insertElementFor(t)
	case "li":
		tb.framesetOk = false
		stack := tb.stack
		for i := len(stack) - 1; i > 0; i-- {
			el := stack[i]
			if el.nameIs("li") {
				tb.processEndTag("li")
				break
			}
			if isSpecial(el) && !inList(el.normalName(), inBodyStartLiBreakers) {
				break
			}
		}
		if tb.inButtonScope("p") {
			tb.processEndTag("p")
		}
		tb.insertElementFor(t)
	case "html":
		tb.error("html in body")
		if tb.onStack("template") {
			return false
		}
		if len(tb.stack) > 0 {
			mergeAttributes(t, tb.stack[0])
		}
	case "body":
		tb.error("body in body")
		stack := tb.stack
		if len(stack) < 2 || !stack[1].nameIs("body") || tb.onStack("template") {
			return false
		}
		tb.framesetOk = false
		if body := tb.getFromStack("body"); body != nil {
			mergeAttributes(t, body)
		}
	case "frameset":
		tb.error("frameset in body")
		stack := tb.stack
		if len(stack) < 2 || !stack[1].nameIs("body") {
			return false
		} else if !tb.framesetOk {
			return false
		} else {
			if second := stack[1]; second.parent != nil {
				second.remove()
			}
			for len(tb.stack) > 1 {
				tb.stack = tb.stack[:len(tb.stack)-1]
			}
			tb.insertElementFor(t)
			tb.state = stInFrameset
		}
	case "form":
		if tb.formElement != nil && !tb.isParsingTemplateContents() {
			tb.error("nested form")
			return false
		}
		if tb.inButtonScope("p") {
			tb.closeElement("p")
		}
		tb.insertFormElement(t, true)
	case "plaintext":
		if tb.inButtonScope("p") {
			tb.processEndTag("p")
		}
		tb.insertElementFor(t)
		tb.tokeniser.transition(stPlaintext)
	case "button":
		if tb.inButtonScope("button") {
			tb.error("nested button")
			tb.processEndTag("button")
			tb.process(t)
		} else {
			tb.reconstructFormattingElements()
			tb.insertElementFor(t)
			tb.framesetOk = false
		}
	case "nobr":
		tb.reconstructFormattingElements()
		if tb.inScope("nobr") {
			tb.error("nested nobr")
			tb.processEndTag("nobr")
			tb.reconstructFormattingElements()
		}
		el := tb.insertElementFor(t)
		tb.pushActiveFormattingElements(el)
	case "table":
		if tb.doc.quirks != quirksQuirks && tb.inButtonScope("p") {
			tb.processEndTag("p")
		}
		tb.insertElementFor(t)
		tb.framesetOk = false
		tb.state = stInTable
	case "input":
		if tb.inScope("select") {
			tb.error("input in select")
			tb.popStackToClose("select")
		}
		tb.reconstructFormattingElements()
		el := tb.insertEmptyElementFor(t)
		if !equalsIgnoreAsciiCase(el.attr("type"), "hidden") {
			tb.framesetOk = false
		}
	case "hr":
		if tb.inButtonScope("p") {
			tb.processEndTag("p")
		}
		if tb.inScope("select") {
			tb.generateImpliedEndTags()
			if tb.inScope("option") || tb.inScope("optgroup") {
				tb.error("hr in select")
			}
		}
		tb.insertEmptyElementFor(t)
		tb.framesetOk = false
	case "image":
		if tb.getFromStack("svg") == nil {
			img := &Token{typ: TokStartTag, name: "img", normalName: "img", attrs: t.attrs, selfClosing: t.selfClosing}
			return tb.process(img)
		}
		tb.insertElementFor(t)
	case "textarea":
		tb.tokeniser.ignoreLeadingLf()
		tb.framesetOk = false
		handleTextState(t, tb, tagFor(t.name, t.normalName, nsHTML).textState())
	case "xmp":
		if tb.inButtonScope("p") {
			tb.processEndTag("p")
		}
		tb.reconstructFormattingElements()
		tb.framesetOk = false
		handleTextState(t, tb, tagFor(t.name, t.normalName, nsHTML).textState())
	case "iframe":
		tb.framesetOk = false
		handleTextState(t, tb, tagFor(t.name, t.normalName, nsHTML).textState())
	case "noembed":
		handleTextState(t, tb, tagFor(t.name, t.normalName, nsHTML).textState())
	case "noscript":
		tb.reconstructFormattingElements()
		tb.startNoscript(t)
	case "select":
		if tb.inScope("select") {
			tb.error("nested select")
			tb.popStackToClose("select")
			break
		}
		tb.reconstructFormattingElements()
		tb.insertElementFor(t)
		tb.framesetOk = false
	case "math":
		tb.reconstructFormattingElements()
		tb.insertForeignElementFor(t, nsMathML)
	case "svg":
		tb.reconstructFormattingElements()
		tb.insertForeignElementFor(t, nsSVG)
	case "h1", "h2", "h3", "h4", "h5", "h6":
		if tb.inButtonScope("p") {
			tb.processEndTag("p")
		}
		if tb.hasCurrentElement() && inList(tb.currentElement().normalName(), headings) {
			tb.error("nested heading")
			tb.pop()
		}
		tb.insertElementFor(t)
	case "pre", "listing":
		if tb.inButtonScope("p") {
			tb.processEndTag("p")
		}
		tb.insertElementFor(t)
		tb.tokeniser.ignoreLeadingLf()
		tb.framesetOk = false
	case "dd", "dt":
		tb.framesetOk = false
		stack := tb.stack
		bottom := len(stack) - 1
		upper := bottom - maxStackScan
		if upper < 0 {
			upper = 0
		}
		for i := bottom; i >= upper; i-- {
			el := stack[i]
			if inList(el.normalName(), ddDt) {
				tb.processEndTag(el.normalName())
				break
			}
			if isSpecial(el) && !inList(el.normalName(), inBodyStartLiBreakers) {
				break
			}
		}
		if tb.inButtonScope("p") {
			tb.processEndTag("p")
		}
		tb.insertElementFor(t)
	case "option":
		if tb.inScope("select") {
			tb.generateImpliedEndTagsExclude("optgroup")
			if tb.inScope("option") {
				tb.error("option in select")
			}
		} else if tb.currentElementIs("option") {
			tb.processEndTag("option")
		}
		tb.reconstructFormattingElements()
		tb.insertElementFor(t)
	case "optgroup":
		if tb.inScope("select") {
			tb.generateImpliedEndTags()
			if tb.inScope("option") || tb.inScope("optgroup") {
				tb.error("optgroup in select")
			}
		} else if tb.currentElementIs("option") {
			tb.processEndTag("option")
		}
		tb.reconstructFormattingElements()
		tb.insertElementFor(t)
	case "rb", "rtc":
		if tb.inScope("ruby") {
			tb.generateImpliedEndTags()
			if !tb.currentElementIs("ruby") {
				tb.error("ruby scope")
			}
		}
		tb.insertElementFor(t)
	case "rp", "rt":
		if tb.inScope("ruby") {
			tb.generateImpliedEndTagsExclude("rtc")
			if !tb.currentElementIs("rtc") && !tb.currentElementIs("ruby") {
				tb.error("ruby scope")
			}
		}
		tb.insertElementFor(t)
	case "area", "br", "embed", "img", "keygen", "wbr":
		tb.reconstructFormattingElements()
		tb.insertEmptyElementFor(t)
		tb.framesetOk = false
	case "b", "big", "code", "em", "font", "i", "s", "small", "strike", "strong", "tt", "u":
		tb.reconstructFormattingElements()
		el := tb.insertElementFor(t)
		tb.pushActiveFormattingElements(el)
	default:
		if inList(name, inBodyStartToHead) {
			return tb.processState(t, stInHead)
		}
		tag := tagFor(t.name, t.normalName, nsHTML)
		if textState := tag.textState(); textState != stNone {
			handleTextState(t, tb, textState)
		} else if inList(name, inBodyStartPClosers) {
			if tb.inButtonScope("p") {
				tb.processEndTag("p")
			}
			tb.insertElementFor(t)
		} else if inList(name, inBodyStartApplets) {
			tb.reconstructFormattingElements()
			tb.insertElementFor(t)
			tb.insertMarkerToFormattingElements()
			tb.framesetOk = false
		} else if inList(name, inBodyStartMedia) {
			tb.insertEmptyElementFor(t)
		} else if inList(name, inBodyStartDrop) {
			tb.error("dropped start tag")
			return false
		} else {
			tb.reconstructFormattingElements()
			tb.insertElementFor(t)
		}
	}
	return true
}

func inBodyEndTag(t *Token, tb *TreeBuilder) bool {
	name := t.normalName
	switch name {
	case "template":
		tb.processState(t, stInHead)
	case "sarcasm", "span":
		return anyOtherEndTag(t, tb)
	case "li":
		if !tb.inListItemScope(name) {
			tb.error("li end out of scope")
			return false
		}
		tb.generateImpliedEndTagsExclude(name)
		tb.popStackToClose(name)
	case "body":
		if !tb.inScope("body") {
			tb.error("body end out of scope")
			return false
		}
		tb.state = stAfterBody
	case "html":
		if !tb.onStack("body") {
			tb.error("html end with no body")
			return false
		}
		tb.state = stAfterBody
		return tb.process(t)
	case "form":
		if !tb.isParsingTemplateContents() {
			currentForm := tb.formElement
			tb.formElement = nil
			if currentForm == nil || !tb.inScope(name) {
				tb.error("form end with no form")
				return false
			}
			tb.generateImpliedEndTags()
			tb.removeFromStack(currentForm)
		} else {
			if !tb.inScope(name) {
				tb.error("form end out of scope")
				return false
			}
			tb.generateImpliedEndTags()
			tb.popStackToClose(name)
		}
	case "p":
		if !tb.inButtonScope(name) {
			tb.error("p end with no p")
			tb.processStartTag(name)
			return tb.process(t)
		}
		tb.generateImpliedEndTagsExclude(name)
		tb.popStackToClose(name)
	case "dd", "dt":
		if !tb.inScope(name) {
			tb.error("dd/dt end out of scope")
			return false
		}
		tb.generateImpliedEndTagsExclude(name)
		tb.popStackToClose(name)
	case "h1", "h2", "h3", "h4", "h5", "h6":
		if !tb.hasHeadingInScope() {
			tb.error("heading end out of scope")
			return false
		}
		tb.generateImpliedEndTagsExclude(name)
		tb.popStackToCloseNames(headings)
	case "br":
		tb.error("br end")
		tb.processStartTag("br")
		return false
	default:
		if inList(name, inBodyEndAdoptionFormatters) {
			return inBodyEndTagAdoption(t, tb)
		} else if inList(name, inBodyEndClosers) {
			if !tb.inScope(name) {
				tb.error("end tag out of scope")
				return false
			}
			tb.generateImpliedEndTags()
			tb.popStackToClose(name)
		} else if inList(name, inBodyStartApplets) {
			if !tb.inScope("name") {
				if !tb.inScope(name) {
					tb.error("applet end out of scope")
					return false
				}
				tb.generateImpliedEndTags()
				tb.popStackToClose(name)
				tb.clearFormattingElementsToLastMarker()
			}
		} else {
			return anyOtherEndTag(t, tb)
		}
	}
	return true
}

func anyOtherEndTag(t *Token, tb *TreeBuilder) bool {
	name := t.normalName
	if tb.getFromStack(name) == nil {
		tb.error("end tag with no start")
		return false
	}
	for pos := len(tb.stack) - 1; pos >= 0; pos-- {
		node := tb.stack[pos]
		if node.nameIs(name) {
			tb.generateImpliedEndTagsExclude(name)
			tb.popStackToClose(name)
			break
		} else if isSpecial(node) {
			tb.error("special element in the way")
			return false
		}
	}
	return true
}

func inBodyEndTagAdoption(t *Token, tb *TreeBuilder) bool {
	subject := t.normalName

	if tb.currentElementIs(subject) && !tb.isInActiveFormattingElements(tb.currentElement()) {
		tb.pop()
		return true
	}

	for outer := 0; outer < 8; outer++ {
		formatEl := tb.getActiveFormattingElement(subject)
		if formatEl == nil {
			return anyOtherEndTag(t, tb)
		}

		stack := tb.stack
		formatPos := -1
		for i := len(stack) - 1; i >= 0; i-- {
			if stack[i] == formatEl {
				formatPos = i
				break
			}
		}
		if formatPos == -1 {
			tb.error("formatting element not on stack")
			tb.removeFromActiveFormattingElements(formatEl)
			return true
		}
		if !tb.inScopeEl(formatEl) {
			tb.error("formatting element not in scope")
			return false
		}

		var furthestBlock *Node
		blockPos := formatPos + 1
		for ; blockPos < len(stack); blockPos++ {
			el := stack[blockPos]
			if isSpecial(el) {
				furthestBlock = el
				break
			}
		}

		if furthestBlock == nil {
			for tb.currentElement() != formatEl {
				tb.pop()
			}
			tb.pop()
			tb.removeFromActiveFormattingElements(formatEl)
			return true
		}

		if formatPos == 0 {
			tb.error("no open parent element")
			return true
		}
		commonAncestor := stack[formatPos-1]

		bookmark := formatEl
		lastNode := furthestBlock
		inner := 0

		for nodePos := blockPos - 1; ; nodePos-- {
			inner++
			if nodePos < 0 || nodePos >= len(tb.stack) {
				tb.error("formatting element no longer open")
				return true
			}
			node := tb.stack[nodePos]
			if node == formatEl {
				break
			}
			if inner > 3 {
				tb.removeFromActiveFormattingElements(node)
			}
			if !tb.isInActiveFormattingElements(node) {
				tb.removeFromStack(node)
				continue
			}
			replacement := tb.recreateElement(node)
			tb.replaceActiveFormattingElement(node, replacement)
			tb.stack[nodePos] = replacement
			node = replacement

			if lastNode == furthestBlock {
				bookmark = node
			}
			node.appendChild(lastNode)
			lastNode = node
		}

		tb.insertAdopted(lastNode, commonAncestor)
		replacement := tb.recreateElement(formatEl)
		replacement.appendChildren(append([]*Node(nil), furthestBlock.children...))
		furthestBlock.appendChild(replacement)
		tb.replaceFormattingElement(formatEl, replacement, bookmark)
		tb.removeFromStack(formatEl)
		tb.insertOnStackAfter(furthestBlock, replacement)
	}
	return true
}

func (tb *TreeBuilder) insertOnStackAfter(after, in *Node) {
	idx := -1
	for i := len(tb.stack) - 1; i >= 0; i-- {
		if tb.stack[i] == after {
			idx = i
			break
		}
	}
	if idx == -1 {
		tb.stack = append(tb.stack, in)
		return
	}
	tb.stack = append(tb.stack, nil)
	copy(tb.stack[idx+2:], tb.stack[idx+1:])
	tb.stack[idx+1] = in
}

func inTableProcess(t *Token, tb *TreeBuilder) bool {
	if t.isCharacter() && tb.hasCurrentElement() && inList(tb.currentElement().normalName(), inTableFoster) {
		tb.resetPendingTableCharacters()
		tb.originalState = tb.state
		tb.state = stInTableText
		return tb.process(t)
	}
	if t.isComment() {
		tb.insertCommentNode(t)
		return true
	}
	if t.isDoctype() {
		tb.error("doctype in table")
		return false
	}
	if t.isStartTag() {
		name := t.normalName
		switch {
		case name == "caption":
			tb.clearStackToTableContext()
			tb.insertMarkerToFormattingElements()
			tb.insertElementFor(t)
			tb.state = stInCaption
		case name == "colgroup":
			tb.clearStackToTableContext()
			tb.insertElementFor(t)
			tb.state = stInColumnGroup
		case name == "col":
			tb.clearStackToTableContext()
			tb.processStartTag("colgroup")
			return tb.process(t)
		case inList(name, inTableToBody):
			tb.clearStackToTableContext()
			tb.insertElementFor(t)
			tb.state = stInTableBody
		case inList(name, inTableAddBody):
			tb.clearStackToTableContext()
			tb.processStartTag("tbody")
			return tb.process(t)
		case name == "table":
			tb.error("nested table")
			if !tb.inTableScope(name) {
				return false
			}
			tb.popStackToClose(name)
			if !tb.resetInsertionMode() {
				tb.insertElementFor(t)
				return true
			}
			return tb.process(t)
		case inList(name, inTableToHead):
			return tb.processState(t, stInHead)
		case name == "noscript":
			tb.startNoscript(t)
		case name == "input":
			if !(t.hasAttributes() && equalsIgnoreAsciiCase(t.attrValue("type"), "hidden")) {
				return inTableAnythingElse(t, tb)
			}
			tb.insertEmptyElementFor(t)
		case name == "form":
			tb.error("form in table")
			if tb.formElement != nil && !tb.isParsingTemplateContents() {
				return false
			}
			tb.insertFormElement(t, false)
		default:
			return inTableAnythingElse(t, tb)
		}
		return true
	}
	if t.isEndTag() {
		name := t.normalName
		switch {
		case name == "table":
			if !tb.inTableScope(name) {
				tb.error("table end out of scope")
				return false
			}
			tb.popStackToClose("table")
			tb.resetInsertionMode()
		case inList(name, inTableEndErr):
			tb.error("end tag in InTable")
			return false
		case name == "template":
			tb.processState(t, stInHead)
		default:
			return inTableAnythingElse(t, tb)
		}
		return true
	}
	if t.isEOF() {
		return tb.processState(t, stInBody)
	}
	return inTableAnythingElse(t, tb)
}

func inTableAnythingElse(t *Token, tb *TreeBuilder) bool {
	tb.error("anything else in table")
	tb.processWithFosterInserts(t)
	return true
}

func (t *Token) attrValue(key string) string {
	if t.attrs == nil {
		return ""
	}
	if v, ok := t.attrs.getIgnoreCase(key); ok {
		return v
	}
	return ""
}

func foreignContentProcess(t *Token, tb *TreeBuilder) bool {
	switch t.typ {
	case TokCharacter:
		disableFrameset := tb.framesetOk && !isBlank(t.data)
		tb.insertCharacterNodeReplace(t, true)
		if disableFrameset {
			tb.framesetOk = false
		}
	case TokComment:
		tb.insertCommentNode(t)
	case TokDoctype:
		tb.error("doctype in foreign content")
	case TokStartTag:
		if inList(t.normalName, inForeignToHtml) {
			return breakoutToHtml(t, tb)
		}
		if t.normalName == "font" && (t.hasAttributeIgnoreCase("color") || t.hasAttributeIgnoreCase("face") || t.hasAttributeIgnoreCase("size")) {
			return breakoutToHtml(t, tb)
		}
		namespace := tb.currentElement().tag.namespace
		tb.insertForeignElementFor(t, namespace)
		tag := tagFor(t.name, t.normalName, namespace)
		if ts := tag.textState(); ts != stNone {
			if t.normalName == "script" {
				tb.tokeniser.transition(stScriptData)
			} else {
				tb.tokeniser.transition(ts)
			}
		}
	case TokEndTag:
		if t.normalName == "br" || t.normalName == "p" {
			return breakoutToHtml(t, tb)
		}
		if t.normalName == "script" && tb.currentElementIs("script") {
			tb.pop()
			return true
		}
		if len(tb.stack) == 0 {
			return true
		}
		i := len(tb.stack) - 1
		el := tb.stack[i]
		for i != 0 {
			if el.nameIs(t.normalName) {
				tb.popStackToCloseAnyNamespace(el.normalName())
				return true
			}
			i--
			el = tb.stack[i]
			if el.tag.namespace == nsHTML {
				return tb.processState(t, tb.state)
			}
		}
	}
	return true
}

func breakoutToHtml(t *Token, tb *TreeBuilder) bool {
	for len(tb.stack) > 0 {
		current := tb.currentElement()
		if current.tag.namespace == nsHTML {
			break
		}
		tb.pop()
	}
	return tb.processState(t, tb.state)
}
