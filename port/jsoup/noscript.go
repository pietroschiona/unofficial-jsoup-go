// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

// noscript island, mirroring HtmlTreeBuilder.startNoscript/processNoscriptToken.
// Content inside <noscript> is inserted as plain markup but cannot change the
// parser context (e.g. an <a> does not kick the parser out of InHead), and the
// form element pointer is isolated for the duration of the island.

func (tb *TreeBuilder) startNoscript(startTag *Token) {
	boundary := tb.insertElementFor(startTag)
	tb.enterNoscript(boundary)
}

func (tb *TreeBuilder) enterNoscript(boundary *Node) {
	tb.noscriptBoundary = boundary
	tb.noscriptForm = tb.formElement
	tb.formElement = nil
}

func (tb *TreeBuilder) restoreNoscriptState() {
	tb.noscriptBoundary = nil
	tb.formElement = tb.noscriptForm
	tb.noscriptForm = nil
}

func (tb *TreeBuilder) inNoscriptScope(name string) bool {
	if tb.noscriptBoundary == nil {
		return false
	}
	for i := len(tb.stack) - 1; i >= 0; i-- {
		el := tb.stack[i]
		if el == tb.noscriptBoundary {
			return false
		}
		if el.nameIs(name) {
			return true
		}
	}
	return false
}

func (tb *TreeBuilder) noscriptBoundaryIndex() int {
	for i := len(tb.stack) - 1; i >= 0; i-- {
		if tb.stack[i] == tb.noscriptBoundary {
			return i
		}
	}
	return -1
}

func (tb *TreeBuilder) endNoscript() {
	boundary := tb.noscriptBoundaryIndex()
	if boundary == -1 {
		tb.error("noscript boundary not on stack")
		tb.restoreNoscriptState()
		return
	}
	if tb.stack[len(tb.stack)-1] != tb.noscriptBoundary {
		tb.error("noscript closed while boundary not current")
	}
	for len(tb.stack) > boundary {
		tb.pop()
	}
	tb.restoreNoscriptState()
}

func (tb *TreeBuilder) processNoscriptToken(tok *Token) bool {
	switch tok.typ {
	case TokStartTag:
		return tb.insertNoscriptStartTag(tok)
	case TokEndTag:
		return tb.closeNoscriptEndTag(tok)
	case TokComment:
		tb.insertCommentNode(tok)
		return true
	case TokCharacter:
		tb.insertCharacterNode(tok)
		if !isBlank(tok.data) {
			tb.framesetOk = false
		}
		return true
	case TokDoctype:
		tb.error("doctype in noscript island")
		return false
	case TokEOF:
		tb.error("eof in noscript island")
		tb.endNoscript()
		return tb.process(tok)
	default:
		return false
	}
}

func (tb *TreeBuilder) insertNoscriptStartTag(tok *Token) bool {
	textState := tagFor(tok.name, tok.normalName, nsHTML).textState()
	el := tb.insertElementFor(tok)
	if textState != stNone {
		if tok.selfClosing {
			if tb.currentElement() == el {
				tb.pop()
			}
		} else {
			tb.tokeniser.transition(textState)
			tb.originalState = tb.state
			tb.state = stText
		}
	}
	tb.framesetOk = false
	return true
}

func (tb *TreeBuilder) closeNoscriptEndTag(tok *Token) bool {
	name := tok.normalName
	if name == "noscript" {
		tb.endNoscript()
		return true
	}
	if !tb.inNoscriptScope(name) {
		tb.error("end tag outside noscript island")
		return false
	}
	if !tb.currentElementIs(name) {
		tb.error("end tag in noscript island not current")
	}
	tb.popStackToClose(name)
	return true
}
