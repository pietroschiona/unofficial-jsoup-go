// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import (
	"strings"
)

const (
	replacementChar rune = 0xFFFD
	replacementStr       = "\uFFFD"
	nullChar        rune = 0
)

var notCharRefChars = []rune{'\t', '\n', '\r', '\f', ' ', '<', '&'}

var attributeNameChars = []rune{'\t', '\n', '\f', '\r', ' ', '"', '\'', '/', '<', '=', '>', '?'}

var attributeValueUnquoted = []rune{0, '\t', '\n', '\f', '\r', ' ', '"', '&', '\'', '<', '=', '>', '`'}

var win1252Extensions = []rune{
	0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D, 0x008F,
	0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D, 0x017E, 0x0178,
}

type tokeniserState int

const (
	stNone tokeniserState = iota
	stData
	stDataWhitespace
	stCharacterReferenceInData
	stRcdata
	stCharacterReferenceInRcdata
	stRawtext
	stScriptData
	stPlaintext
	stTagOpen
	stEndTagOpen
	stTagName
	stRcdataLessthanSign
	stRCDATAEndTagOpen
	stRCDATAEndTagName
	stRawtextLessthanSign
	stRawtextEndTagOpen
	stRawtextEndTagName
	stScriptDataLessthanSign
	stScriptDataEndTagOpen
	stScriptDataEndTagName
	stScriptDataEscapeStart
	stScriptDataEscapeStartDash
	stScriptDataEscaped
	stScriptDataEscapedDash
	stScriptDataEscapedDashDash
	stScriptDataEscapedLessthanSign
	stScriptDataEscapedEndTagOpen
	stScriptDataEscapedEndTagName
	stScriptDataDoubleEscapeStart
	stScriptDataDoubleEscaped
	stScriptDataDoubleEscapedDash
	stScriptDataDoubleEscapedDashDash
	stScriptDataDoubleEscapedLessthanSign
	stScriptDataDoubleEscapeEnd
	stBeforeAttributeName
	stAttributeName
	stAfterAttributeName
	stBeforeAttributeValue
	stAttributeValueDoubleQuoted
	stAttributeValueSingleQuoted
	stAttributeValueUnquoted
	stAfterAttributeValueQuoted
	stSelfClosingStartTag
	stBogusComment
	stMarkupDeclarationOpen
	stProcessingInstructionOpen
	stProcessingInstructionTarget
	stAfterProcessingInstructionTarget
	stProcessingInstructionData
	stProcessingInstructionQuestionable
	stCommentStart
	stCommentStartDash
	stComment
	stCommentEndDash
	stCommentEnd
	stCommentEndBang
	stDoctype
	stBeforeDoctypeName
	stDoctypeName
	stAfterDoctypeName
	stAfterDoctypePublicKeyword
	stBeforeDoctypePublicIdentifier
	stDoctypePublicIdentifierDoubleQuoted
	stDoctypePublicIdentifierSingleQuoted
	stAfterDoctypePublicIdentifier
	stBetweenDoctypePublicAndSystemIdentifiers
	stAfterDoctypeSystemKeyword
	stBeforeDoctypeSystemIdentifier
	stDoctypeSystemIdentifierDoubleQuoted
	stDoctypeSystemIdentifierSingleQuoted
	stAfterDoctypeSystemIdentifier
	stBogusDoctype
	stDoctypeInternalSubset
	stCdataSection
)

// syntax selects the tokeniser's output syntax; mirrors Tokeniser.syntax.
const (
	syntaxHTML = iota
	syntaxXML
)

type Tokeniser struct {
	reader *Reader
	tb     *TreeBuilder
	syntax int

	state        tokeniserState
	emitPending  *Token
	lastStartTag string

	charPending    *Token
	tagPending     *Token
	commentPending *Token
	doctypePending *Token
	piPending      *Token

	dataBuffer strings.Builder

	attrName          strings.Builder
	attrValue         strings.Builder
	hasEmptyAttrValue bool
}

func newTokeniser(tb *TreeBuilder, r *Reader) *Tokeniser {
	return &Tokeniser{
		reader:      r,
		tb:          tb,
		syntax:      syntaxHTML,
		state:       stData,
		charPending: newCharToken(),
	}
}

// newXMLTokeniser builds a tokeniser in XML syntax, per
// Tokeniser's `syntax == treeBuilder instanceof XmlTreeBuilder ? xml : html`.
func newXMLTokeniser(r *Reader) *Tokeniser {
	return &Tokeniser{
		reader:      r,
		syntax:      syntaxXML,
		state:       stData,
		charPending: newCharToken(),
	}
}

func (t *Tokeniser) emitStr(s string) {
	if s == "" {
		return
	}
	t.charPending.data += s
}

func (t *Tokeniser) emitRune(c rune) {
	t.charPending.data += codepointString(c)
	if c == nullChar {
		t.charPending.hasNull = true
	}
}

func (t *Tokeniser) emitCodepoints(cps []rune) {
	if len(cps) > 0 && cps[0] == 0 {
		t.charPending.hasNull = true
	}
	var sb strings.Builder
	for _, c := range cps {
		writeCodepoint(&sb, c)
	}
	t.charPending.data += sb.String()
}

func (t *Tokeniser) emitToken(tok *Token) {
	t.emitPending = tok
	if tok.typ == TokStartTag {
		t.lastStartTag = tok.normalName
	}
}

func (t *Tokeniser) transition(s tokeniserState) { t.state = s }

func (t *Tokeniser) advanceTransition(s tokeniserState) {
	t.state = s
	t.reader.advance()
}

func (t *Tokeniser) emitCharacters() { t.emitPending = t.charPending }

func (t *Tokeniser) read() *Token {
	for t.emitPending == nil {
		t.step()
	}
	tok := t.emitPending
	if tok != t.charPending && t.charPending.data != "" {
		return t.charPending
	}
	t.emitPending = nil
	return tok
}

func (t *Tokeniser) readWhitespace() *Token {
	if t.state == stData && t.emitPending == nil {
		t.transition(stDataWhitespace)
	}
	return t.read()
}

func (t *Tokeniser) createTagPending(start bool) *Token {
	typ := TokStartTag
	if !start {
		typ = TokEndTag
	}
	t.tagPending = &Token{typ: typ}
	return t.tagPending
}

func (t *Tokeniser) newAttribute() {
	name := t.attrName.String()
	if name != "" {
		if t.tagPending.attrs == nil {
			t.tagPending.attrs = &Attributes{}
		}
		if t.tagPending.attrs.size() < 512 {
			var val string
			hasVal := false
			if t.attrValue.Len() > 0 {
				val = t.attrValue.String()
				hasVal = true
			} else if t.hasEmptyAttrValue {
				val = ""
				hasVal = true
			}
			t.tagPending.attrs.add(name, val, hasVal)
		}
	}
	t.attrName.Reset()
	t.attrValue.Reset()
	t.hasEmptyAttrValue = false
}

func (t *Tokeniser) appendAttributeNameStr(s string) {
	t.attrName.WriteString(strings.ReplaceAll(s, "\x00", replacementStr))
}

func (t *Tokeniser) appendAttributeNameRune(c rune) { t.attrName.WriteRune(c) }

func (t *Tokeniser) appendAttributeValueStr(s string) { t.attrValue.WriteString(s) }

func (t *Tokeniser) appendAttributeValueRune(c rune) { writeCodepoint(&t.attrValue, c) }

func (t *Tokeniser) appendAttributeValueCodepoints(cps []rune) {
	for _, c := range cps {
		writeCodepoint(&t.attrValue, c)
	}
}

func (t *Tokeniser) setEmptyAttributeValue() { t.hasEmptyAttrValue = true }

func (t *Tokeniser) emitTagPending() {
	if t.attrName.Len() > 0 {
		t.newAttribute()
	}
	t.emitToken(t.tagPending)
}

func (t *Tokeniser) isAppropriateEndTagToken() bool {
	return t.lastStartTag != "" && t.tagPending.normalName == t.lastStartTag
}

func (t *Tokeniser) isAppropriateEndTagPrefix(next rune) bool {
	if t.lastStartTag == "" {
		return false
	}
	candidate := t.tagPending.normalName
	length := len(candidate)
	return length < len(t.lastStartTag) &&
		strings.HasPrefix(t.lastStartTag, candidate) &&
		rune(t.lastStartTag[length]) == asciiLowerRune(next)
}

func (t *Tokeniser) isWhitespaceReference() bool {
	ref := t.peekCharacterReference()
	if ref == nil {
		return false
	}
	for _, c := range ref {
		if !isWhitespaceRune(c) {
			return false
		}
	}
	return true
}

func (t *Tokeniser) peekCharacterReference() []rune {
	t.reader.markPos()
	defer t.reader.rewindToMark()
	t.reader.advance()
	return t.consumeCharacterReference(nil, false, true)
}

// consumeCharacterReference mirrors Tokeniser.consumeCharacterReference.
func (t *Tokeniser) consumeCharacterReference(additional *rune, inAttribute, peek bool) []rune {
	if t.reader.isEmpty() {
		return nil
	}
	if additional != nil && *additional == t.reader.current() {
		return nil
	}
	if t.reader.matchesAny(notCharRefChars...) {
		return nil
	}
	if !peek {
		t.reader.markPos()
	}
	if t.reader.matchConsume("#") {
		hexMode := t.reader.matchConsumeIgnoreCase("X")
		var numRef string
		if hexMode {
			numRef = t.reader.consumeHexSequence()
		} else {
			numRef = t.reader.consumeDigitSequence()
		}
		if numRef == "" {
			t.rewindReference(peek)
			return nil
		}
		if !peek {
			t.reader.unmark()
		}
		t.reader.matchConsume(";")
		base := int32(10)
		if hexMode {
			base = 16
		}
		charval := int32(0)
		valid := true
		for i := 0; i < len(numRef); i++ {
			var d int32
			c := numRef[i]
			switch {
			case c >= '0' && c <= '9':
				d = int32(c - '0')
			case c >= 'a' && c <= 'f':
				d = int32(c-'a') + 10
			case c >= 'A' && c <= 'F':
				d = int32(c-'A') + 10
			default:
				d = -1
			}
			if d < 0 || d >= base {
				valid = false
				break
			}
			charval = charval*base + d
			if charval > 0x10FFFF {
				valid = false
				break
			}
		}
		if !valid {
			charval = -1
		}
		if charval == -1 || charval > 0x10FFFF || charval == 0 {
			return []rune{replacementChar}
		}
		if charval >= 0x80 && charval < 0x80+rune(len(win1252Extensions)) {
			charval = win1252Extensions[charval-0x80]
		}
		return []rune{charval}
	}

	nameRef := t.reader.consumeLetterThenDigitSequence()
	looksLegit := t.reader.matches(';')
	found := isBaseNamedEntity(nameRef) || (isNamedEntity(nameRef) && looksLegit)
	if !found {
		t.rewindReference(peek)
		if inAttribute {
			return nil
		}
		prefix := findEntityPrefix(nameRef)
		if prefix == "" {
			return nil
		}
		t.reader.matchConsume(prefix)
		nameRef = prefix
	}
	if inAttribute && (t.reader.matchesAsciiAlpha() || t.reader.matchesDigit() || t.reader.matches('=')) {
		t.rewindReference(peek)
		return nil
	}
	if !peek {
		t.reader.unmark()
	}
	t.reader.matchConsume(";")
	return codepointsForName(nameRef)
}

func (t *Tokeniser) rewindReference(peek bool) {
	t.reader.rewindToMark()
	if peek {
		t.reader.markPos()
		t.reader.advance()
	}
}

func (t *Tokeniser) ignoreLeadingLf() {
	if t.reader.matches('\r') || t.reader.matches('\n') {
		if t.reader.consume() == '\r' {
			t.reader.matchConsume("\n")
		}
	} else if t.reader.matches('&') {
		ref := t.peekCharacterReference()
		if ref == nil || len(ref) != 1 || ref[0] != '\n' {
			return
		}
		t.reader.advance()
		t.consumeCharacterReference(nil, false, false)
	}
}

func (t *Tokeniser) createBogusCommentPending() {
	t.commentPending = &Token{typ: TokComment, bogus: true}
}

func (t *Tokeniser) createCommentPending() {
	t.commentPending = &Token{typ: TokComment}
}

func (t *Tokeniser) emitCommentPending() { t.emitToken(t.commentPending) }

func (t *Tokeniser) createDoctypePending() {
	t.doctypePending = &Token{typ: TokDoctype}
}

func (t *Tokeniser) emitDoctypePending() { t.emitToken(t.doctypePending) }

func (t *Tokeniser) createPiPending() {
	t.piPending = &Token{typ: TokComment, isPI: true}
}

func (t *Tokeniser) emitPiPending() { t.emitToken(t.piPending) }

// createXmlDeclPending mirrors Tokeniser.createXmlDeclPending: an XML declaration
// (<?xml ...?> or a markup declaration <!ELEMENT ...>) is tokenised like a tag.
func (t *Tokeniser) createXmlDeclPending(isDeclaration bool) *Token {
	t.tagPending = &Token{typ: TokXmlDecl, isDeclaration: isDeclaration}
	return t.tagPending
}

func (t *Tokeniser) createTempBuffer() { t.dataBuffer.Reset() }

// isCdataAllowed mirrors Tokeniser.isCdataAllowed: CDATA sections are always
// allowed in XML, and in HTML only within foreign (non-HTML) content.
func (t *Tokeniser) isCdataAllowed() bool {
	if t.syntax == syntaxXML {
		return true
	}
	return t.tb != nil && t.tb.hasCurrentElement() && t.tb.currentElement().tag.namespace != nsHTML
}

func (t *Tokeniser) isCustomEndTagNameChar(c rune) bool {
	return c != '<' && c != '/' && c != '>' && !isWhitespaceRune(c)
}

func isHtmlPiTarget(c rune) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_'
}

// isPiWhitespace mirrors TokeniserState.isProcessingInstructionWhitespace: form
// feed separates target and data only in HTML.
func (t *Tokeniser) isPiWhitespace(c rune) bool {
	return c == '\t' || c == '\n' || c == '\r' || c == ' ' || (t.syntax != syntaxXML && c == '\f')
}

func (t *Tokeniser) handleDataEndTag(elseTransition tokeniserState) {
	r := t.reader
	if r.matchesAsciiAlpha() {
		t.tagPending.appendTagName(r.consumeLetterSequence())
		return
	}
	if !r.isEmpty() {
		c := r.current()
		if t.isCustomEndTagNameChar(c) && t.isAppropriateEndTagPrefix(c) {
			r.advance()
			t.tagPending.appendTagName(string(c))
			return
		}
	}
	if t.isAppropriateEndTagToken() && !r.isEmpty() {
		switch r.current() {
		case '\t', '\n', '\r', '\f', ' ':
			r.advance()
			t.transition(stBeforeAttributeName)
			return
		case '/':
			r.advance()
			t.transition(stSelfClosingStartTag)
			return
		case '>':
			r.advance()
			t.emitTagPending()
			t.transition(stData)
			return
		}
	}
	t.emitStr("</")
	t.emitStr(t.tagPending.name)
	t.transition(elseTransition)
}

func (t *Tokeniser) readEndTag(endTagNameState, textState tokeniserState) {
	if t.reader.matchesAsciiAlpha() {
		t.createTagPending(false)
		t.transition(endTagNameState)
	} else {
		t.emitStr("</")
		t.transition(textState)
	}
}

func (t *Tokeniser) handleDataDoubleEscapeTag(primary, fallback tokeniserState) {
	r := t.reader
	if r.matchesAsciiAlpha() {
		name := r.consumeLetterSequence()
		t.dataBuffer.WriteString(asciiLower(name))
		t.emitStr(name)
		return
	}
	c := r.consume()
	switch c {
	case '\t', '\n', '\r', '\f', ' ', '/', '>':
		if t.dataBuffer.String() == "script" {
			t.transition(primary)
		} else {
			t.transition(fallback)
		}
		t.emitRune(c)
	default:
		r.unconsume()
		t.transition(fallback)
	}
}

func (t *Tokeniser) readRawData(current, advance tokeniserState) {
	r := t.reader
	switch r.current() {
	case '<':
		t.advanceTransition(advance)
	case nullChar:
		r.advance()
		t.emitRune(replacementChar)
	case eofRune:
		t.emitToken(&Token{typ: TokEOF})
	default:
		t.emitStr(r.consumeRawData())
	}
}

func (t *Tokeniser) readCharRef(advance tokeniserState) {
	c := t.consumeCharacterReference(nil, false, false)
	if c == nil {
		t.emitRune('&')
	} else {
		t.emitCodepoints(c)
	}
	t.transition(advance)
}
