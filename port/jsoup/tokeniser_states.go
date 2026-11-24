// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "strings"

// step executes one state machine transition, mirroring TokeniserState.read.
func (t *Tokeniser) step() {
	r := t.reader
	switch t.state {
	case stData:
		switch r.current() {
		case '&':
			t.advanceTransition(stCharacterReferenceInData)
		case '<':
			t.advanceTransition(stTagOpen)
		case nullChar:
			t.emitRune(r.consume())
		case eofRune:
			t.emitToken(&Token{typ: TokEOF})
		default:
			t.emitStr(r.consumeData())
		}
	case stDataWhitespace:
		c := r.current()
		if isWhitespaceRune(c) {
			t.emitStr(r.consumeWhitespace())
		} else if c == '&' && t.isWhitespaceReference() {
			r.advance()
			ref := t.consumeCharacterReference(nil, false, false)
			if ref != nil {
				t.emitCodepoints(ref)
			}
		} else {
			t.transition(stData)
			if c != nullChar && t.charPending.data != "" {
				t.emitCharacters()
			}
		}
	case stCharacterReferenceInData:
		t.readCharRef(stData)
	case stRcdata:
		switch r.current() {
		case '&':
			t.advanceTransition(stCharacterReferenceInRcdata)
		case '<':
			t.advanceTransition(stRcdataLessthanSign)
		case nullChar:
			r.advance()
			t.emitRune(replacementChar)
		case eofRune:
			t.emitToken(&Token{typ: TokEOF})
		default:
			t.emitStr(r.consumeData())
		}
	case stCharacterReferenceInRcdata:
		t.readCharRef(stRcdata)
	case stRawtext:
		t.readRawData(stRawtext, stRawtextLessthanSign)
	case stScriptData:
		t.readRawData(stScriptData, stScriptDataLessthanSign)
	case stPlaintext:
		switch r.current() {
		case nullChar:
			r.advance()
			t.emitRune(replacementChar)
		case eofRune:
			t.emitToken(&Token{typ: TokEOF})
		default:
			t.emitStr(r.consumeTo(nullChar))
		}
	case stTagOpen:
		switch r.current() {
		case '!':
			t.advanceTransition(stMarkupDeclarationOpen)
		case '/':
			t.advanceTransition(stEndTagOpen)
		case '?':
			t.advanceTransition(stProcessingInstructionOpen)
		default:
			if r.matchesAsciiAlpha() {
				t.createTagPending(true)
				t.transition(stTagName)
			} else {
				t.emitRune('<')
				t.transition(stData)
			}
		}
	case stEndTagOpen:
		if r.isEmpty() {
			t.emitStr("</")
			t.transition(stData)
		} else if r.matchesAsciiAlpha() {
			t.createTagPending(false)
			t.transition(stTagName)
		} else if r.matches('>') {
			t.advanceTransition(stData)
		} else {
			t.createBogusCommentPending()
			t.transition(stBogusComment)
		}
	case stTagName:
		t.tagPending.appendTagName(r.consumeTagName())
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
			t.transition(stBeforeAttributeName)
		case '/':
			t.transition(stSelfClosingStartTag)
		case '>':
			t.emitTagPending()
			t.transition(stData)
		case nullChar:
			t.tagPending.appendTagName(replacementStr)
		case eofRune:
			t.transition(stData)
		default:
			t.tagPending.appendTagName(string(c))
		}
	case stRcdataLessthanSign:
		if r.matches('/') {
			t.advanceTransition(stRCDATAEndTagOpen)
		} else {
			t.emitRune('<')
			t.transition(stRcdata)
		}
	case stRCDATAEndTagOpen:
		t.readEndTag(stRCDATAEndTagName, stRcdata)
	case stRCDATAEndTagName:
		t.handleDataEndTag(stRcdata)
	case stRawtextLessthanSign:
		if r.matches('/') {
			t.advanceTransition(stRawtextEndTagOpen)
		} else {
			t.emitRune('<')
			t.transition(stRawtext)
		}
	case stRawtextEndTagOpen:
		t.readEndTag(stRawtextEndTagName, stRawtext)
	case stRawtextEndTagName:
		t.handleDataEndTag(stRawtext)
	case stScriptDataLessthanSign:
		switch r.current() {
		case '/':
			r.advance()
			t.transition(stScriptDataEndTagOpen)
		case '!':
			r.advance()
			t.emitStr("<!")
			t.transition(stScriptDataEscapeStart)
		default:
			t.emitRune('<')
			t.transition(stScriptData)
		}
	case stScriptDataEndTagOpen:
		t.readEndTag(stScriptDataEndTagName, stScriptData)
	case stScriptDataEndTagName:
		t.handleDataEndTag(stScriptData)
	case stScriptDataEscapeStart:
		if r.matches('-') {
			t.emitRune('-')
			t.advanceTransition(stScriptDataEscapeStartDash)
		} else {
			t.transition(stScriptData)
		}
	case stScriptDataEscapeStartDash:
		if r.matches('-') {
			t.emitRune('-')
			t.advanceTransition(stScriptDataEscapedDashDash)
		} else {
			t.transition(stScriptData)
		}
	case stScriptDataEscaped:
		if r.isEmpty() {
			t.transition(stData)
			return
		}
		switch r.current() {
		case '-':
			t.emitRune('-')
			t.advanceTransition(stScriptDataEscapedDash)
		case '<':
			t.advanceTransition(stScriptDataEscapedLessthanSign)
		case nullChar:
			r.advance()
			t.emitRune(replacementChar)
		default:
			t.emitStr(r.consumeToAny('-', '<', nullChar))
		}
	case stScriptDataEscapedDash:
		if r.isEmpty() {
			t.transition(stData)
			return
		}
		c := r.consume()
		switch c {
		case '-':
			t.emitRune(c)
			t.transition(stScriptDataEscapedDashDash)
		case '<':
			t.transition(stScriptDataEscapedLessthanSign)
		case nullChar:
			t.emitRune(replacementChar)
			t.transition(stScriptDataEscaped)
		default:
			t.emitRune(c)
			t.transition(stScriptDataEscaped)
		}
	case stScriptDataEscapedDashDash:
		if r.isEmpty() {
			t.transition(stData)
			return
		}
		c := r.consume()
		switch c {
		case '-':
			t.emitRune(c)
		case '<':
			t.transition(stScriptDataEscapedLessthanSign)
		case '>':
			t.emitRune(c)
			t.transition(stScriptData)
		case nullChar:
			t.emitRune(replacementChar)
			t.transition(stScriptDataEscaped)
		default:
			t.emitRune(c)
			t.transition(stScriptDataEscaped)
		}
	case stScriptDataEscapedLessthanSign:
		if r.matchesAsciiAlpha() {
			t.createTempBuffer()
			t.dataBuffer.WriteRune(asciiLowerRune(r.current()))
			t.emitRune('<')
			t.emitRune(r.current())
			t.advanceTransition(stScriptDataDoubleEscapeStart)
		} else if r.matches('/') {
			t.advanceTransition(stScriptDataEscapedEndTagOpen)
		} else {
			t.emitRune('<')
			t.transition(stScriptDataEscaped)
		}
	case stScriptDataEscapedEndTagOpen:
		t.readEndTag(stScriptDataEscapedEndTagName, stScriptDataEscaped)
	case stScriptDataEscapedEndTagName:
		t.handleDataEndTag(stScriptDataEscaped)
	case stScriptDataDoubleEscapeStart:
		t.handleDataDoubleEscapeTag(stScriptDataDoubleEscaped, stScriptDataEscaped)
	case stScriptDataDoubleEscaped:
		c := r.current()
		switch c {
		case '-':
			t.emitRune(c)
			t.advanceTransition(stScriptDataDoubleEscapedDash)
		case '<':
			t.emitRune(c)
			t.advanceTransition(stScriptDataDoubleEscapedLessthanSign)
		case nullChar:
			r.advance()
			t.emitRune(replacementChar)
		case eofRune:
			t.transition(stData)
		default:
			t.emitStr(r.consumeToAny('-', '<', nullChar))
		}
	case stScriptDataDoubleEscapedDash:
		c := r.consume()
		switch c {
		case '-':
			t.emitRune(c)
			t.transition(stScriptDataDoubleEscapedDashDash)
		case '<':
			t.emitRune(c)
			t.transition(stScriptDataDoubleEscapedLessthanSign)
		case nullChar:
			t.emitRune(replacementChar)
			t.transition(stScriptDataDoubleEscaped)
		case eofRune:
			t.transition(stData)
		default:
			t.emitRune(c)
			t.transition(stScriptDataDoubleEscaped)
		}
	case stScriptDataDoubleEscapedDashDash:
		c := r.consume()
		switch c {
		case '-':
			t.emitRune(c)
		case '<':
			t.emitRune(c)
			t.transition(stScriptDataDoubleEscapedLessthanSign)
		case '>':
			t.emitRune(c)
			t.transition(stScriptData)
		case nullChar:
			t.emitRune(replacementChar)
			t.transition(stScriptDataDoubleEscaped)
		case eofRune:
			t.transition(stData)
		default:
			t.emitRune(c)
			t.transition(stScriptDataDoubleEscaped)
		}
	case stScriptDataDoubleEscapedLessthanSign:
		if r.matches('/') {
			t.emitRune('/')
			t.createTempBuffer()
			t.advanceTransition(stScriptDataDoubleEscapeEnd)
		} else {
			t.transition(stScriptDataDoubleEscaped)
		}
	case stScriptDataDoubleEscapeEnd:
		t.handleDataDoubleEscapeTag(stScriptDataEscaped, stScriptDataDoubleEscaped)
	case stBeforeAttributeName:
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
		case '/':
			t.transition(stSelfClosingStartTag)
		case '>':
			t.emitTagPending()
			t.transition(stData)
		case nullChar:
			r.unconsume()
			t.newAttribute()
			t.transition(stAttributeName)
		case eofRune:
			t.transition(stData)
		case '"', '\'', '=':
			t.newAttribute()
			t.appendAttributeNameRune(c)
			t.transition(stAttributeName)
		case '?':
			// Handle trailing ? in <?xml...?>; otherwise treated as a name start
			if t.tagPending.typ != TokXmlDecl {
				t.newAttribute()
				r.unconsume()
				t.transition(stAttributeName)
			}
		default:
			t.newAttribute()
			r.unconsume()
			t.transition(stAttributeName)
		}
	case stAttributeName:
		name := r.consumeToAny(attributeNameChars...)
		t.appendAttributeNameStr(name)
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
			t.transition(stAfterAttributeName)
		case '/':
			t.transition(stSelfClosingStartTag)
		case '=':
			t.transition(stBeforeAttributeValue)
		case '>':
			t.emitTagPending()
			t.transition(stData)
		case eofRune:
			t.transition(stData)
		case '"', '\'', '<':
			t.appendAttributeNameRune(c)
		default:
			t.appendAttributeNameRune(c)
		}
	case stAfterAttributeName:
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
		case '/':
			t.transition(stSelfClosingStartTag)
		case '=':
			t.transition(stBeforeAttributeValue)
		case '>':
			t.emitTagPending()
			t.transition(stData)
		case nullChar:
			t.appendAttributeNameRune(replacementChar)
			t.transition(stAttributeName)
		case eofRune:
			t.transition(stData)
		case '"', '\'', '<':
			t.newAttribute()
			t.appendAttributeNameRune(c)
			t.transition(stAttributeName)
		default:
			t.newAttribute()
			r.unconsume()
			t.transition(stAttributeName)
		}
	case stBeforeAttributeValue:
		c := r.current()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
			r.advance()
		case '"':
			r.advance()
			t.transition(stAttributeValueDoubleQuoted)
		case '\'':
			r.advance()
			t.transition(stAttributeValueSingleQuoted)
		case eofRune:
			t.emitToken(&Token{typ: TokEOF})
			t.transition(stData)
		case '>':
			r.advance()
			t.emitTagPending()
			t.transition(stData)
		default:
			t.transition(stAttributeValueUnquoted)
		}
	case stAttributeValueDoubleQuoted:
		t.readAttributeValue(false)
	case stAttributeValueSingleQuoted:
		t.readAttributeValue(true)
	case stAttributeValueUnquoted:
		value := r.consumeToAny(attributeValueUnquoted...)
		if len(value) > 0 {
			t.appendAttributeValueStr(value)
		}
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
			t.transition(stBeforeAttributeName)
		case '&':
			gt := '>'
			ref := t.consumeCharacterReference(&gt, true, false)
			if ref != nil {
				t.appendAttributeValueCodepoints(ref)
			} else {
				t.appendAttributeValueRune('&')
			}
		case '>':
			t.emitTagPending()
			t.transition(stData)
		case nullChar:
			t.appendAttributeValueRune(replacementChar)
		case eofRune:
			t.transition(stData)
		default:
			t.appendAttributeValueRune(c)
		}
	case stAfterAttributeValueQuoted:
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
			t.transition(stBeforeAttributeName)
		case '/':
			t.transition(stSelfClosingStartTag)
		case '>':
			t.emitTagPending()
			t.transition(stData)
		case eofRune:
			t.transition(stData)
		default:
			r.unconsume()
			t.transition(stBeforeAttributeName)
		}
	case stSelfClosingStartTag:
		c := r.consume()
		switch c {
		case '>':
			t.tagPending.selfClosing = true
			t.emitTagPending()
			t.transition(stData)
		case eofRune:
			t.transition(stData)
		default:
			r.unconsume()
			t.transition(stBeforeAttributeName)
		}
	case stBogusComment:
		t.commentPending.data += r.consumeToAny('>', nullChar)
		if r.current() == nullChar {
			r.advance()
			t.commentPending.data += replacementStr
			return
		}
		next := r.current()
		if next == '>' || next == eofRune {
			r.consume()
			t.emitCommentPending()
			t.transition(stData)
		}
	case stMarkupDeclarationOpen:
		if r.matchConsume("--") {
			t.createCommentPending()
			t.transition(stCommentStart)
		} else if r.matchConsumeIgnoreCase("DOCTYPE") {
			t.transition(stDoctype)
		} else if r.matchConsume("[CDATA[") {
			if t.isCdataAllowed() {
				t.createTempBuffer()
				t.transition(stCdataSection)
			} else {
				t.createBogusCommentPending()
				t.commentPending.data += "[CDATA["
				t.transition(stBogusComment)
			}
		} else {
			if t.syntax == syntaxXML && r.matchesAsciiAlpha() {
				// <!ENTITY and friends are XML declarations, with tag-like handling
				t.createXmlDeclPending(true)
				t.transition(stTagName)
			} else {
				t.createBogusCommentPending()
				t.transition(stBogusComment)
			}
		}
	case stCdataSection:
		t.dataBuffer.WriteString(r.consumeToAny(']', nullChar))
		if r.current() == nullChar {
			t.dataBuffer.WriteRune(r.consume()) // tree building decides whether to replace or remove nulls
			return
		}
		if r.matchConsume("]]>") || r.isEmpty() {
			t.emitToken(&Token{typ: TokCharacter, data: t.dataBuffer.String(), isCData: true})
			t.transition(stData)
		} else if r.matches(']') {
			t.dataBuffer.WriteRune(r.consume())
		}
	case stProcessingInstructionOpen:
		if t.syntax == syntaxXML {
			if r.isEmpty() {
				t.emitToken(&Token{typ: TokEOF})
			} else {
				t.createPiPending()
				t.transition(stProcessingInstructionTarget)
			}
		} else if r.matchesAsciiAlpha() || r.matches('_') {
			t.createPiPending()
			t.transition(stProcessingInstructionTarget)
		} else if r.isEmpty() {
			t.emitToken(&Token{typ: TokEOF})
		} else {
			t.createBogusCommentPending()
			t.commentPending.data += "?"
			t.transition(stBogusComment)
		}
	case stProcessingInstructionTarget:
		c := r.current()
		if t.isPiWhitespace(c) || c == '?' || c == '>' {
			target := t.piPending.target
			if t.syntax == syntaxXML {
				switch {
				case target == "" || c == '>':
					t.createBogusCommentPending()
					t.commentPending.data += "?" + target
					t.transition(stBogusComment)
				case strings.EqualFold(target, "xml"):
					// XML declarations retain their attribute-backed XmlDeclaration representation
					decl := t.createXmlDeclPending(false)
					decl.name = target
					decl.normalName = asciiLower(target)
					t.transition(stBeforeAttributeName)
				case c == '?':
					r.advance()
					t.transition(stProcessingInstructionQuestionable)
				default:
					t.transition(stAfterProcessingInstructionTarget)
				}
			} else if strings.EqualFold(target, "xml") || strings.EqualFold(target, "xml-stylesheet") {
				t.createBogusCommentPending()
				t.commentPending.data += "?" + target
				t.transition(stBogusComment)
			} else {
				t.transition(stAfterProcessingInstructionTarget)
			}
		} else if r.isEmpty() {
			t.emitToken(&Token{typ: TokEOF})
		} else if isHtmlPiTarget(c) {
			t.piPending.target += string(r.consume())
		} else {
			t.createBogusCommentPending()
			t.commentPending.data += "?" + t.piPending.target
			t.transition(stBogusComment)
		}
	case stAfterProcessingInstructionTarget:
		if t.isPiWhitespace(r.current()) {
			r.advance()
		} else {
			t.transition(stProcessingInstructionData)
		}
	case stProcessingInstructionData:
		c := r.current()
		if c == '?' {
			r.advance()
			t.transition(stProcessingInstructionQuestionable)
		} else if c == '>' && t.syntax != syntaxXML {
			r.advance()
			t.transition(stData)
			t.emitPiPending()
		} else if r.isEmpty() {
			t.emitToken(&Token{typ: TokEOF})
		} else {
			t.piPending.data += string(r.consume())
		}
	case stProcessingInstructionQuestionable:
		if r.matches('>') {
			r.advance()
			t.transition(stData)
			t.emitPiPending()
		} else if r.isEmpty() {
			t.emitToken(&Token{typ: TokEOF})
		} else {
			t.piPending.data += "?"
			t.transition(stProcessingInstructionData)
		}
	case stCommentStart:
		c := r.consume()
		switch c {
		case '-':
			t.transition(stCommentStartDash)
		case nullChar:
			t.commentPending.data += replacementStr
			t.transition(stComment)
		case '>':
			t.emitCommentPending()
			t.transition(stData)
		case eofRune:
			t.emitCommentPending()
			t.transition(stData)
		default:
			r.unconsume()
			t.transition(stComment)
		}
	case stCommentStartDash:
		c := r.current()
		switch c {
		case '-':
			r.advance()
			t.transition(stCommentEnd)
		case '>':
			r.advance()
			t.emitCommentPending()
			t.transition(stData)
		case eofRune:
			t.emitCommentPending()
			t.transition(stData)
		default:
			t.commentPending.data += "-"
			t.transition(stComment)
		}
	case stComment:
		c := r.current()
		switch c {
		case '-':
			t.advanceTransition(stCommentEndDash)
		case nullChar:
			r.advance()
			t.commentPending.data += replacementStr
		case eofRune:
			t.emitCommentPending()
			t.transition(stData)
		default:
			t.commentPending.data += r.consumeToAny('-', nullChar)
		}
	case stCommentEndDash:
		c := r.consume()
		switch c {
		case '-':
			t.transition(stCommentEnd)
		case nullChar:
			t.commentPending.data += "-" + replacementStr
			t.transition(stComment)
		case eofRune:
			t.emitCommentPending()
			t.transition(stData)
		default:
			t.commentPending.data += "-" + string(c)
			t.transition(stComment)
		}
	case stCommentEnd:
		c := r.consume()
		switch c {
		case '>':
			t.emitCommentPending()
			t.transition(stData)
		case nullChar:
			t.commentPending.data += "--" + replacementStr
			t.transition(stComment)
		case '!':
			t.transition(stCommentEndBang)
		case '-':
			t.commentPending.data += "-"
		case eofRune:
			t.emitCommentPending()
			t.transition(stData)
		default:
			t.commentPending.data += "--" + string(c)
			t.transition(stComment)
		}
	case stCommentEndBang:
		c := r.consume()
		switch c {
		case '-':
			t.commentPending.data += "--!"
			t.transition(stCommentEndDash)
		case '>':
			t.emitCommentPending()
			t.transition(stData)
		case nullChar:
			t.commentPending.data += "--!" + replacementStr
			t.transition(stComment)
		case eofRune:
			t.emitCommentPending()
			t.transition(stData)
		default:
			t.commentPending.data += "--!" + string(c)
			t.transition(stComment)
		}
	case stDoctype:
		c := r.current()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
			t.advanceTransition(stBeforeDoctypeName)
		case '>':
			t.transition(stBeforeDoctypeName)
		case eofRune:
			t.createDoctypePending()
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			t.transition(stBeforeDoctypeName)
		}
	case stBeforeDoctypeName:
		if r.matchesAsciiAlpha() {
			t.createDoctypePending()
			t.transition(stDoctypeName)
			return
		}
		c := r.current()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
			r.advance()
		case nullChar:
			t.createDoctypePending()
			t.doctypePending.name += replacementStr
			t.advanceTransition(stDoctypeName)
		case '>':
			t.createDoctypePending()
			t.doctypePending.forceQuirks = true
			r.advance()
			t.emitDoctypePending()
			t.transition(stData)
		case eofRune:
			t.createDoctypePending()
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			t.createDoctypePending()
			t.doctypePending.name += string(c)
			t.advanceTransition(stDoctypeName)
		}
	case stDoctypeName:
		if r.matchesAsciiAlpha() {
			t.doctypePending.name += r.consumeLetterSequence()
			return
		}
		c := r.consume()
		switch c {
		case '>':
			t.emitDoctypePending()
			t.transition(stData)
		case '\t', '\n', '\r', '\f', ' ':
			t.transition(stAfterDoctypeName)
		case nullChar:
			t.doctypePending.name += replacementStr
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			t.doctypePending.name += string(c)
		}
	case stAfterDoctypeName:
		if r.isEmpty() {
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
			return
		}
		if r.matchesAny('\t', '\n', '\r', '\f', ' ') {
			r.advance()
		} else if r.matches('>') {
			t.emitDoctypePending()
			t.advanceTransition(stData)
		} else if t.syntax == syntaxXML && r.matches('[') {
			// XML only, so entity round trips are preserved
			t.doctypePending.sawInternalSubset = true
			t.advanceTransition(stDoctypeInternalSubset)
		} else if r.matchConsumeIgnoreCase("PUBLIC") {
			t.doctypePending.pubSysKey = "PUBLIC"
			t.doctypePending.hasPubSysKey = true
			t.transition(stAfterDoctypePublicKeyword)
		} else if r.matchConsumeIgnoreCase("SYSTEM") {
			t.doctypePending.pubSysKey = "SYSTEM"
			t.doctypePending.hasPubSysKey = true
			t.transition(stAfterDoctypeSystemKeyword)
		} else {
			t.doctypePending.forceQuirks = true
			t.transition(stBogusDoctype)
		}
	case stAfterDoctypePublicKeyword:
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
			t.transition(stBeforeDoctypePublicIdentifier)
		case '"':
			t.transition(stDoctypePublicIdentifierDoubleQuoted)
		case '\'':
			t.transition(stDoctypePublicIdentifierSingleQuoted)
		case '>':
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			r.unconsume()
			t.doctypePending.forceQuirks = true
			t.transition(stBogusDoctype)
		}
	case stBeforeDoctypePublicIdentifier:
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
		case '"':
			t.transition(stDoctypePublicIdentifierDoubleQuoted)
		case '\'':
			t.transition(stDoctypePublicIdentifierSingleQuoted)
		case '>':
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			r.unconsume()
			t.doctypePending.forceQuirks = true
			t.transition(stBogusDoctype)
		}
	case stDoctypePublicIdentifierDoubleQuoted:
		c := r.consume()
		switch c {
		case '"':
			t.transition(stAfterDoctypePublicIdentifier)
		case nullChar:
			t.doctypePending.publicID += replacementStr
		case '>':
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			t.doctypePending.publicID += string(c)
		}
	case stDoctypePublicIdentifierSingleQuoted:
		c := r.consume()
		switch c {
		case '\'':
			t.transition(stAfterDoctypePublicIdentifier)
		case nullChar:
			t.doctypePending.publicID += replacementStr
		case '>':
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			t.doctypePending.publicID += string(c)
		}
	case stAfterDoctypePublicIdentifier:
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
			t.transition(stBetweenDoctypePublicAndSystemIdentifiers)
		case '>':
			t.emitDoctypePending()
			t.transition(stData)
		case '[':
			if t.syntax == syntaxXML {
				t.doctypePending.sawInternalSubset = true
				t.transition(stDoctypeInternalSubset)
				break
			}
			r.unconsume()
			t.doctypePending.forceQuirks = true
			t.transition(stBogusDoctype)
		case '"':
			t.transition(stDoctypeSystemIdentifierDoubleQuoted)
		case '\'':
			t.transition(stDoctypeSystemIdentifierSingleQuoted)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			r.unconsume()
			t.doctypePending.forceQuirks = true
			t.transition(stBogusDoctype)
		}
	case stBetweenDoctypePublicAndSystemIdentifiers:
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
		case '>':
			t.emitDoctypePending()
			t.transition(stData)
		case '[':
			r.unconsume()
			t.doctypePending.forceQuirks = true
			t.transition(stBogusDoctype)
		case '"':
			t.transition(stDoctypeSystemIdentifierDoubleQuoted)
		case '\'':
			t.transition(stDoctypeSystemIdentifierSingleQuoted)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			r.unconsume()
			t.doctypePending.forceQuirks = true
			t.transition(stBogusDoctype)
		}
	case stAfterDoctypeSystemKeyword:
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
			t.transition(stBeforeDoctypeSystemIdentifier)
		case '>':
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		case '"':
			t.transition(stDoctypeSystemIdentifierDoubleQuoted)
		case '\'':
			t.transition(stDoctypeSystemIdentifierSingleQuoted)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			r.unconsume()
			t.doctypePending.forceQuirks = true
			t.transition(stBogusDoctype)
		}
	case stBeforeDoctypeSystemIdentifier:
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
		case '"':
			t.transition(stDoctypeSystemIdentifierDoubleQuoted)
		case '\'':
			t.transition(stDoctypeSystemIdentifierSingleQuoted)
		case '>':
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			r.unconsume()
			t.doctypePending.forceQuirks = true
			t.transition(stBogusDoctype)
		}
	case stDoctypeSystemIdentifierDoubleQuoted:
		c := r.consume()
		switch c {
		case '"':
			t.transition(stAfterDoctypeSystemIdentifier)
		case nullChar:
			t.doctypePending.systemID += replacementStr
		case '>':
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			t.doctypePending.systemID += string(c)
		}
	case stDoctypeSystemIdentifierSingleQuoted:
		c := r.consume()
		switch c {
		case '\'':
			t.transition(stAfterDoctypeSystemIdentifier)
		case nullChar:
			t.doctypePending.systemID += replacementStr
		case '>':
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			t.doctypePending.systemID += string(c)
		}
	case stAfterDoctypeSystemIdentifier:
		c := r.consume()
		switch c {
		case '\t', '\n', '\r', '\f', ' ':
		case '>':
			t.emitDoctypePending()
			t.transition(stData)
		case '[':
			if t.syntax == syntaxXML {
				t.doctypePending.sawInternalSubset = true
				t.transition(stDoctypeInternalSubset)
				break
			}
			r.unconsume()
			t.transition(stBogusDoctype)
		case eofRune:
			t.doctypePending.forceQuirks = true
			t.emitDoctypePending()
			t.transition(stData)
		default:
			r.unconsume()
			t.transition(stBogusDoctype)
		}
	case stDoctypeInternalSubset:
		readDoctypeInternalSubset(t, r)
	case stBogusDoctype:
		c := r.current()
		switch c {
		case '>':
			r.advance()
			t.emitDoctypePending()
			t.transition(stData)
		case nullChar:
			r.advance()
		case eofRune:
			t.emitDoctypePending()
			t.transition(stData)
		default:
			r.advance()
		}
	}
}

// readAttributeValue handles both quoted attribute value states.
func (t *Tokeniser) readAttributeValue(single bool) {
	r := t.reader
	value := r.consumeAttributeQuoted(single)
	if len(value) > 0 {
		t.appendAttributeValueStr(value)
	} else {
		t.setEmptyAttributeValue()
	}
	c := r.consume()
	quote := '"'
	if single {
		quote = '\''
	}
	switch c {
	case quote:
		t.transition(stAfterAttributeValueQuoted)
	case '&':
		ref := t.consumeCharacterReference(&quote, true, false)
		if ref != nil {
			t.appendAttributeValueCodepoints(ref)
		} else {
			t.appendAttributeValueRune('&')
		}
	case nullChar:
		t.appendAttributeValueRune(replacementChar)
	case eofRune:
		t.transition(stData)
	default:
		t.appendAttributeValueRune(c)
	}
}

// readDoctypeInternalSubset mirrors TokeniserState.readDoctypeInternalSubset:
// reads an XML doctype internal subset as opaque text so it can be re-emitted
// without parsing declarations. Only used in XML mode; HTML drops it as bogus.
func readDoctypeInternalSubset(t *Tokeniser, r *Reader) {
	const (
		ctxNone = iota
		ctxSingleQuote
		ctxDoubleQuote
		ctxComment
		ctxPI
	)
	context := ctxNone
	for {
		c := r.consume()
		switch c {
		case '\'':
			t.doctypePending.internalSubset += string(c)
			if context == ctxSingleQuote {
				context = ctxNone
			} else if context == ctxNone {
				context = ctxSingleQuote
			}
		case '"':
			t.doctypePending.internalSubset += string(c)
			if context == ctxDoubleQuote {
				context = ctxNone
			} else if context == ctxNone {
				context = ctxDoubleQuote
			}
		case '<':
			t.doctypePending.internalSubset += string(c)
			if context == ctxNone {
				if r.matchConsume("!--") {
					t.doctypePending.internalSubset += "!--"
					context = ctxComment
				} else if r.matchConsume("?") {
					t.doctypePending.internalSubset += "?"
					context = ctxPI
				}
			}
		case '-':
			t.doctypePending.internalSubset += string(c)
			if context == ctxComment && r.matchConsume("->") {
				t.doctypePending.internalSubset += "->"
				context = ctxNone
			}
		case '?':
			t.doctypePending.internalSubset += string(c)
			if context == ctxPI && r.matches('>') {
				r.advance()
				t.doctypePending.internalSubset += ">"
				context = ctxNone
			}
		case ']':
			if context == ctxNone {
				ws := r.consumeWhitespace()
				if r.matches('>') {
					r.advance()
					t.emitDoctypePending()
					t.transition(stData)
					return
				}
				t.doctypePending.internalSubset += string(c) + ws
				break
			}
			t.doctypePending.internalSubset += string(c)
		case nullChar:
			t.doctypePending.internalSubset += replacementStr
		case eofRune:
			t.emitDoctypePending()
			t.transition(stData)
			return
		default:
			t.doctypePending.internalSubset += string(c)
		}
	}
}
