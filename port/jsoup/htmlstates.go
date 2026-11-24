// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

// Insertion modes, mirroring HtmlTreeBuilderState.

var (
	inHeadEmpty         = []string{"base", "basefont", "bgsound", "link"}
	inHeadRaw           = []string{"noframes", "style"}
	inHeadEnd           = []string{"body", "br", "html"}
	afterHeadBody       = []string{"body", "br", "html"}
	beforeHtmlToHead    = []string{"body", "br", "head", "html"}
	inBodyStartToHead   = []string{"base", "basefont", "bgsound", "link", "meta", "noframes", "script", "style", "template", "title"}
	inBodyStartPClosers = []string{"address", "article", "aside", "blockquote", "center", "details", "dialog", "dir", "div", "dl",
		"fieldset", "figcaption", "figure", "footer", "header", "hgroup", "main", "menu", "nav", "ol",
		"p", "search", "section", "summary", "ul"}
	headings              = []string{"h1", "h2", "h3", "h4", "h5", "h6"}
	inBodyStartLiBreakers = []string{"address", "div", "p"}
	ddDt                  = []string{"dd", "dt"}
	inBodyStartApplets    = []string{"applet", "marquee", "object"}
	inBodyStartMedia      = []string{"param", "source", "track"}
	inBodyStartDrop       = []string{"caption", "col", "colgroup", "frame", "head", "tbody", "td", "tfoot", "th", "thead", "tr"}
	inBodyEndClosers      = []string{"address", "article", "aside", "blockquote", "button", "center", "details", "dialog", "dir", "div",
		"dl", "fieldset", "figcaption", "figure", "footer", "header", "hgroup", "listing", "main", "menu",
		"nav", "ol", "pre", "search", "section", "select", "summary", "ul"}
	inBodyEndOtherErrors        = []string{"body", "dd", "dt", "html", "li", "optgroup", "option", "p", "rb", "rp", "rt", "rtc", "tbody", "td", "tfoot", "th", "thead", "tr"}
	inBodyEndAdoptionFormatters = []string{"a", "b", "big", "code", "em", "font", "i", "nobr", "s", "small", "strike", "strong", "tt", "u"}
	inTableToBody               = []string{"tbody", "tfoot", "thead"}
	inTableAddBody              = []string{"td", "th", "tr"}
	inTableToHead               = []string{"script", "style", "template"}
	inCellNames                 = []string{"td", "th"}
	inCellBody                  = []string{"body", "caption", "col", "colgroup", "html"}
	inCellTable                 = []string{"table", "tbody", "tfoot", "thead", "tr"}
	inCellCol                   = []string{"caption", "col", "colgroup", "tbody", "td", "tfoot", "th", "thead", "tr"}
	inTableEndErr               = []string{"body", "caption", "col", "colgroup", "html", "tbody", "td", "tfoot", "th", "thead", "tr"}
	inTableBodyExit             = []string{"caption", "col", "colgroup", "tbody", "tfoot", "thead"}
	inTableBodyEndIgnore        = []string{"body", "caption", "col", "colgroup", "html", "td", "th", "tr"}
	inRowMissing                = []string{"caption", "col", "colgroup", "tbody", "tfoot", "thead", "tr"}
	inRowIgnore                 = []string{"body", "caption", "col", "colgroup", "html", "td", "th"}
	inTableEndIgnore            = []string{"tbody", "tfoot", "thead"}
	inCaptionIgnore             = []string{"body", "col", "colgroup", "html", "tbody", "td", "tfoot", "th", "thead", "tr"}
	inTemplateToHead            = []string{"base", "basefont", "bgsound", "link", "meta", "noframes", "script", "style", "template", "title"}
	inTemplateToTable           = []string{"caption", "colgroup", "tbody", "tfoot", "thead"}
	inForeignToHtml             = []string{"b", "big", "blockquote", "body", "br", "center", "code", "dd", "div", "dl", "dt", "em", "embed", "h1", "h2", "h3", "h4", "h5", "h6", "head", "hr", "i", "img", "li", "listing", "menu", "meta", "nobr", "ol", "p", "pre", "ruby", "s", "small", "span", "strike", "strong", "sub", "sup", "table", "tt", "u", "ul", "var"}
)

func isWhitespaceTok(t *Token) bool {
	return t.isCharacter() && isBlank(t.data)
}

func processInState(t *Token, tb *TreeBuilder, s hState) bool {
	switch s {
	case stInitial:
		if isWhitespaceTok(t) {
			return true
		}
		if t.isComment() {
			tb.insertCommentNode(t)
		} else if t.isDoctype() {
			name := asciiLower(t.name)
			dt := &Node{kind: nkDoctype, dtName: name, hasName: name != ""}
			if t.hasPubSysKey {
				dt.dtPubSysKey = t.pubSysKey
				dt.hasPubSysKey = t.pubSysKey != ""
			}
			dt.dtPublicID = t.publicID
			dt.hasPublicID = !isBlank(t.publicID)
			dt.dtSystemID = t.systemID
			dt.hasSystemID = !isBlank(t.systemID)
			if dt.hasPublicID {
				dt.dtPubSysKey = "PUBLIC"
				dt.hasPubSysKey = true
			} else if dt.hasSystemID {
				dt.dtPubSysKey = "SYSTEM"
				dt.hasPubSysKey = true
			}
			if t.hasPubSysKey && t.pubSysKey != "" {
				dt.dtPubSysKey = t.pubSysKey
				dt.hasPubSysKey = true
			}
			tb.doc.appendChild(dt)
			if t.forceQuirks || name != "html" || equalsIgnoreAsciiCase(t.publicID, "HTML") {
				tb.doc.quirks = quirksQuirks
			}
			tb.state = stBeforeHtml
		} else {
			tb.doc.quirks = quirksQuirks
			tb.state = stBeforeHtml
			return tb.process(t)
		}
		return true

	case stBeforeHtml:
		if t.isDoctype() {
			tb.error("doctype in BeforeHtml")
			return false
		}
		if t.isComment() {
			tb.insertCommentNode(t)
		} else if isWhitespaceTok(t) {
			tb.insertCharacterNode(t)
		} else if t.isStartTag() && t.normalName == "html" {
			tb.insertElementFor(t)
			tb.state = stBeforeHead
		} else if t.isEndTag() && inList(t.normalName, beforeHtmlToHead) {
			tb.processStartTag("html")
			tb.state = stBeforeHead
			return tb.process(t)
		} else if t.isEndTag() {
			tb.error("end tag in BeforeHtml")
			return false
		} else {
			tb.processStartTag("html")
			tb.state = stBeforeHead
			return tb.process(t)
		}
		return true

	case stBeforeHead:
		if isWhitespaceTok(t) {
			tb.insertCharacterNode(t)
		} else if t.isComment() {
			tb.insertCommentNode(t)
		} else if t.isDoctype() {
			tb.error("doctype in BeforeHead")
			return false
		} else if t.isStartTag() && t.normalName == "html" {
			return processInState(t, tb, stInBody)
		} else if t.isStartTag() && t.normalName == "head" {
			head := tb.insertElementFor(t)
			tb.headElement = head
			tb.state = stInHead
		} else if t.isEndTag() && inList(t.normalName, beforeHtmlToHead) {
			tb.processStartTag("head")
			return tb.process(t)
		} else if t.isEndTag() {
			tb.error("end tag in BeforeHead")
			return false
		} else {
			tb.processStartTag("head")
			return tb.process(t)
		}
		return true

	case stInHead:
		if isWhitespaceTok(t) {
			tb.insertCharacterNode(t)
			return true
		}
		switch t.typ {
		case TokComment:
			tb.insertCommentNode(t)
		case TokDoctype:
			tb.error("doctype in InHead")
			return false
		case TokStartTag:
			name := t.normalName
			if name == "html" {
				return processInState(t, tb, stInBody)
			} else if inList(name, inHeadEmpty) {
				el := tb.insertEmptyElementFor(t)
				if name == "base" && el.hasAttr("href") {
					tb.maybeSetBaseUri(el)
				}
			} else if name == "meta" {
				tb.insertEmptyElementFor(t)
			} else if name == "title" {
				handleTextState(t, tb, tagFor(t.name, t.normalName, nsHTML).textState())
			} else if inList(name, inHeadRaw) {
				handleTextState(t, tb, tagFor(t.name, t.normalName, nsHTML).textState())
			} else if name == "noscript" {
				tb.startNoscript(t)
			} else if name == "script" {
				handleTextState(t, tb, stScriptData)
			} else if name == "head" {
				tb.error("head in InHead")
				return false
			} else if name == "template" {
				tb.insertElementFor(t)
				tb.insertMarkerToFormattingElements()
				tb.framesetOk = false
				tb.state = stInTemplate
				tb.pushTemplateMode(stInTemplate)
			} else {
				tb.processEndTag("head")
				return tb.process(t)
			}
		case TokEndTag:
			name := t.normalName
			if name == "head" {
				tb.pop()
				tb.state = stAfterHead
			} else if inList(name, inHeadEnd) {
				tb.processEndTag("head")
				return tb.process(t)
			} else if name == "template" {
				if !tb.onStack(name) {
					tb.error("template end without open template")
				} else {
					tb.generateImpliedEndTagsThorough()
					tb.popStackToClose(name)
					tb.clearFormattingElementsToLastMarker()
					tb.popTemplateMode()
					tb.resetInsertionMode()
				}
			} else {
				tb.error("end tag in InHead")
				return false
			}
		default:
			tb.processEndTag("head")
			return tb.process(t)
		}
		return true

	case stAfterHead:
		if isWhitespaceTok(t) {
			tb.insertCharacterNode(t)
		} else if t.isComment() {
			tb.insertCommentNode(t)
		} else if t.isDoctype() {
			tb.error("doctype in AfterHead")
		} else if t.isStartTag() {
			name := t.normalName
			if name == "html" {
				return processInState(t, tb, stInBody)
			} else if name == "body" {
				tb.insertElementFor(t)
				tb.framesetOk = false
				tb.state = stInBody
			} else if name == "frameset" {
				tb.insertElementFor(t)
				tb.state = stInFrameset
			} else if inList(name, inBodyStartToHead) {
				tb.error("head content in AfterHead")
				head := tb.headElement
				tb.push(head)
				tb.processState(t, stInHead)
				tb.removeFromStack(head)
			} else if name == "head" {
				tb.error("head in AfterHead")
				return false
			} else {
				tb.processStartTag("body")
				tb.framesetOk = true
				return tb.process(t)
			}
		} else if t.isEndTag() {
			name := t.normalName
			if inList(name, afterHeadBody) {
				tb.processStartTag("body")
				tb.framesetOk = true
				return tb.process(t)
			} else if name == "template" {
				tb.processState(t, stInHead)
			} else {
				tb.error("end tag in AfterHead")
				return false
			}
		} else {
			tb.processStartTag("body")
			tb.framesetOk = true
			return tb.process(t)
		}
		return true

	case stInBody:
		return inBodyProcess(t, tb)

	case stText:
		if t.isCharacter() {
			tb.insertCharacterNode(t)
		} else if t.isEOF() {
			tb.pop()
			tb.state = tb.originalState
			if tb.state == stText {
				tb.state = stInBody
			}
			return tb.process(t)
		} else if t.isEndTag() {
			tb.pop()
			tb.state = tb.originalState
		}
		return true

	case stInTable:
		return inTableProcess(t, tb)

	case stInTableText:
		if t.typ == TokCharacter {
			t.normalizeNulls(false)
			if t.data != "" {
				tb.addPendingTableCharacters(t)
			}
		} else {
			if len(tb.pendingTableCharacters) > 0 {
				pending := tb.pendingTableCharacters
				og := tb.currentToken
				for _, c := range pending {
					tb.currentToken = c
					if !isWhitespaceTok(c) {
						tb.processWithFosterInserts(c)
					} else {
						tb.insertCharacterNode(c)
					}
				}
				tb.currentToken = og
				tb.resetPendingTableCharacters()
			}
			tb.state = tb.originalState
			return tb.process(t)
		}
		return true

	case stInCaption:
		if t.isEndTag() && t.normalName == "caption" {
			if !tb.inTableScope("caption") {
				tb.error("caption end out of scope")
				return false
			}
			tb.generateImpliedEndTags()
			tb.popStackToClose("caption")
			tb.clearFormattingElementsToLastMarker()
			tb.state = stInTable
		} else if (t.isStartTag() && inList(t.normalName, inCellCol)) ||
			(t.isEndTag() && t.normalName == "table") {
			if !tb.inTableScope("caption") {
				tb.error("caption out of scope")
				return false
			}
			tb.generateImpliedEndTags()
			tb.popStackToClose("caption")
			tb.clearFormattingElementsToLastMarker()
			tb.state = stInTable
			inTableProcess(t, tb)
		} else if t.isEndTag() && inList(t.normalName, inCaptionIgnore) {
			tb.error("end tag in InCaption")
			return false
		} else {
			return tb.processState(t, stInBody)
		}
		return true

	case stInColumnGroup:
		if isWhitespaceTok(t) {
			tb.insertCharacterNode(t)
			return true
		}
		switch t.typ {
		case TokComment:
			tb.insertCommentNode(t)
		case TokDoctype:
			tb.error("doctype in InColumnGroup")
		case TokStartTag:
			switch t.normalName {
			case "html":
				return tb.processState(t, stInBody)
			case "col":
				tb.insertEmptyElementFor(t)
			case "template":
				tb.processState(t, stInHead)
			default:
				return columnGroupAnythingElse(t, tb)
			}
		case TokEndTag:
			switch t.normalName {
			case "colgroup":
				if !tb.currentElementIs("colgroup") {
					tb.error("colgroup end mismatch")
					return false
				}
				tb.pop()
				tb.state = stInTable
			case "col":
				tb.error("col end")
				return false
			case "template":
				tb.processState(t, stInHead)
			default:
				return columnGroupAnythingElse(t, tb)
			}
		case TokEOF:
			return tb.processState(t, stInBody)
		default:
			return columnGroupAnythingElse(t, tb)
		}
		return true

	case stInTableBody:
		switch t.typ {
		case TokStartTag:
			name := t.normalName
			if name == "tr" {
				tb.clearStackToTableBodyContext()
				tb.insertElementFor(t)
				tb.state = stInRow
			} else if inList(name, inCellNames) {
				tb.error("cell in InTableBody")
				tb.processStartTag("tr")
				return tb.process(t)
			} else if inList(name, inTableBodyExit) {
				return exitTableBody(t, tb)
			} else {
				return tb.processState(t, stInTable)
			}
		case TokEndTag:
			name := t.normalName
			if inList(name, inTableEndIgnore) {
				if !tb.inTableScope(name) {
					tb.error("table body end out of scope")
					return false
				}
				tb.clearStackToTableBodyContext()
				tb.pop()
				tb.state = stInTable
			} else if name == "table" {
				return exitTableBody(t, tb)
			} else if inList(name, inTableBodyEndIgnore) {
				tb.error("end tag in InTableBody")
				return false
			} else {
				return tb.processState(t, stInTable)
			}
		default:
			return tb.processState(t, stInTable)
		}
		return true

	case stInRow:
		if t.isStartTag() {
			name := t.normalName
			if inList(name, inCellNames) {
				tb.clearStackToTableRowContext()
				tb.insertElementFor(t)
				tb.state = stInCell
				tb.insertMarkerToFormattingElements()
			} else if inList(name, inRowMissing) {
				if !tb.inTableScope("tr") {
					tb.error("row missing")
					return false
				}
				tb.clearStackToTableRowContext()
				tb.pop()
				tb.state = stInTableBody
				return tb.process(t)
			} else {
				return tb.processState(t, stInTable)
			}
		} else if t.isEndTag() {
			name := t.normalName
			if name == "tr" {
				if !tb.inTableScope(name) {
					tb.error("tr end out of scope")
					return false
				}
				tb.clearStackToTableRowContext()
				tb.pop()
				tb.state = stInTableBody
			} else if name == "table" {
				if !tb.inTableScope("tr") {
					tb.error("table end with no row")
					return false
				}
				tb.clearStackToTableRowContext()
				tb.pop()
				tb.state = stInTableBody
				return tb.process(t)
			} else if inList(name, inTableToBody) {
				if !tb.inTableScope(name) {
					tb.error("table body end out of scope")
					return false
				}
				if !tb.inTableScope("tr") {
					return false
				}
				tb.clearStackToTableRowContext()
				tb.pop()
				tb.state = stInTableBody
				return tb.process(t)
			} else if inList(name, inRowIgnore) {
				tb.error("end tag in InRow")
				return false
			} else {
				return tb.processState(t, stInTable)
			}
		} else {
			return tb.processState(t, stInTable)
		}
		return true

	case stInCell:
		if t.isEndTag() {
			name := t.normalName
			if inList(name, inCellNames) {
				if !tb.inTableScope(name) {
					tb.error("cell end out of scope")
					tb.state = stInRow
					return false
				}
				tb.generateImpliedEndTags()
				tb.popStackToClose(name)
				tb.clearFormattingElementsToLastMarker()
				tb.state = stInRow
			} else if inList(name, inCellBody) {
				tb.error("end tag in InCell")
				return false
			} else if inList(name, inCellTable) {
				if !tb.inTableScope(name) {
					tb.error("table end in cell out of scope")
					return false
				}
				closeCell(tb)
				return tb.process(t)
			} else {
				return tb.processState(t, stInBody)
			}
		} else if t.isStartTag() && inList(t.normalName, inCellCol) {
			if !(tb.inTableScope("td") || tb.inTableScope("th")) {
				tb.error("cell start out of scope")
				return false
			}
			closeCell(tb)
			return tb.process(t)
		} else {
			return tb.processState(t, stInBody)
		}
		return true

	case stInTemplate:
		switch t.typ {
		case TokCharacter, TokComment, TokDoctype:
			tb.processState(t, stInBody)
		case TokStartTag:
			name := t.normalName
			if inList(name, inTemplateToHead) {
				tb.processState(t, stInHead)
			} else if inList(name, inTemplateToTable) {
				tb.popTemplateMode()
				tb.pushTemplateMode(stInTable)
				tb.state = stInTable
				return tb.process(t)
			} else if name == "col" {
				tb.popTemplateMode()
				tb.pushTemplateMode(stInColumnGroup)
				tb.state = stInColumnGroup
				return tb.process(t)
			} else if name == "tr" {
				tb.popTemplateMode()
				tb.pushTemplateMode(stInTableBody)
				tb.state = stInTableBody
				return tb.process(t)
			} else if name == "td" || name == "th" {
				tb.popTemplateMode()
				tb.pushTemplateMode(stInRow)
				tb.state = stInRow
				return tb.process(t)
			} else {
				tb.popTemplateMode()
				tb.pushTemplateMode(stInBody)
				tb.state = stInBody
				return tb.process(t)
			}
		case TokEndTag:
			if t.normalName == "template" {
				tb.processState(t, stInHead)
			} else {
				tb.error("end tag in InTemplate")
				return false
			}
		case TokEOF:
			if !tb.onStack("template") {
				return true
			}
			for tb.onStack("template") {
				tb.popStackToClose("template")
				tb.clearFormattingElementsToLastMarker()
				tb.popTemplateMode()
				tb.resetInsertionMode()
			}
			return tb.process(t)
		}
		return true

	case stAfterBody:
		html := tb.getFromStack("html")
		if isWhitespaceTok(t) {
			if html != nil {
				tb.insertCharacterToElement(t, html)
			} else {
				return tb.processState(t, stInBody)
			}
		} else if t.isComment() {
			if html != nil {
				tb.insertCommentNodeTo(t, html)
			} else {
				tb.insertCommentNode(t)
			}
		} else if t.isDoctype() {
			tb.error("doctype in AfterBody")
			return false
		} else if t.isStartTag() && t.normalName == "html" {
			return tb.processState(t, stInBody)
		} else if t.isEndTag() && t.normalName == "html" {
			tb.state = stAfterAfterBody
		} else if t.isEOF() {
			// done
		} else {
			tb.error("token in AfterBody")
			tb.resetBody()
			return tb.process(t)
		}
		return true

	case stInFrameset:
		if t.isCharacter() {
			processFramesetCharacters(t, tb)
		} else if t.isComment() {
			tb.insertCommentNode(t)
		} else if t.isDoctype() {
			tb.error("doctype in InFrameset")
			return false
		} else if t.isStartTag() {
			switch t.normalName {
			case "html":
				return tb.processState(t, stInBody)
			case "frameset":
				tb.insertElementFor(t)
			case "frame":
				tb.insertEmptyElementFor(t)
			case "noframes":
				return tb.processState(t, stInHead)
			default:
				tb.error("start tag in InFrameset")
				return false
			}
		} else if t.isEndTag() && t.normalName == "frameset" {
			if !tb.currentElementIs("frameset") {
				tb.error("frameset end mismatch")
				return false
			}
			tb.pop()
			if !tb.currentElementIs("frameset") {
				tb.state = stAfterFrameset
			}
		} else if t.isEOF() {
			if !tb.currentElementIs("html") {
				tb.error("eof in InFrameset")
				return true
			}
		} else {
			tb.error("token in InFrameset")
			return false
		}
		return true

	case stAfterFrameset:
		if t.isCharacter() {
			processFramesetCharacters(t, tb)
		} else if t.isComment() {
			tb.insertCommentNode(t)
		} else if t.isDoctype() {
			tb.error("doctype in AfterFrameset")
			return false
		} else if t.isStartTag() && t.normalName == "html" {
			return tb.processState(t, stInBody)
		} else if t.isEndTag() && t.normalName == "html" {
			tb.state = stAfterAfterFrameset
		} else if t.isStartTag() && t.normalName == "noframes" {
			return tb.processState(t, stInHead)
		} else if t.isEOF() {
			// complete
		} else {
			tb.error("token in AfterFrameset")
			return false
		}
		return true

	case stAfterAfterBody:
		if t.isComment() {
			tb.insertCommentNodeTo(t, tb.doc)
		} else if t.isDoctype() || (t.isStartTag() && t.normalName == "html") {
			return tb.processState(t, stInBody)
		} else if isWhitespaceTok(t) {
			tb.insertCharacterToElement(t, tb.doc)
		} else if t.isEOF() {
			// done
		} else {
			tb.error("token in AfterAfterBody")
			tb.resetBody()
			return tb.process(t)
		}
		return true

	case stAfterAfterFrameset:
		if t.isComment() {
			tb.insertCommentNodeTo(t, tb.doc)
		} else if t.isDoctype() || isWhitespaceTok(t) || (t.isStartTag() && t.normalName == "html") {
			return tb.processState(t, stInBody)
		} else if t.isEOF() {
			// done
		} else if t.isStartTag() && t.normalName == "noframes" {
			return tb.processState(t, stInHead)
		} else {
			tb.error("token in AfterAfterFrameset")
			return false
		}
		return true

	case stForeignContent:
		return foreignContentProcess(t, tb)
	}
	return true
}

func handleTextState(startTag *Token, tb *TreeBuilder, state tokeniserState) {
	if state != stNone {
		tb.tokeniser.transition(state)
	}
	tb.originalState = tb.state
	tb.state = stText
	tb.insertElementFor(startTag)
}

func columnGroupAnythingElse(t *Token, tb *TreeBuilder) bool {
	if !tb.currentElementIs("colgroup") {
		tb.error("not in colgroup")
		return false
	}
	tb.pop()
	tb.state = stInTable
	tb.process(t)
	return true
}

func exitTableBody(t *Token, tb *TreeBuilder) bool {
	if !(tb.inTableScope("tbody") || tb.inTableScope("thead") || tb.inTableScope("tfoot")) {
		tb.error("table body out of scope")
		return false
	}
	tb.clearStackToTableBodyContext()
	tb.processEndTag(tb.currentElement().normalName())
	return tb.process(t)
}

func closeCell(tb *TreeBuilder) {
	if tb.inTableScope("td") {
		tb.processEndTag("td")
	} else {
		tb.processEndTag("th")
	}
}

func (tb *TreeBuilder) resetPendingTableCharacters() {
	tb.pendingTableCharacters = tb.pendingTableCharacters[:0]
}

func (tb *TreeBuilder) addPendingTableCharacters(c *Token) {
	// copy: the tokeniser reuses and resets its character token
	cp := *c
	tb.pendingTableCharacters = append(tb.pendingTableCharacters, &cp)
}

func processFramesetCharacters(t *Token, tb *TreeBuilder) {
	if isBlank(t.data) {
		tb.insertCharacterNode(t)
		return
	}
	var sb []rune
	for _, c := range t.data {
		if c == '\t' || c == '\n' || c == '\f' || c == '\r' || c == ' ' {
			sb = append(sb, c)
		}
	}
	if len(sb) > 0 {
		t.data = string(sb)
		tb.insertCharacterNode(t)
	}
}

func equalsIgnoreAsciiCase(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if asciiLowerRune(rune(a[i])) != asciiLowerRune(rune(b[i])) {
			return false
		}
	}
	return true
}
