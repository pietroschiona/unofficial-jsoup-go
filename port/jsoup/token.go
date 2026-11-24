// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "strings"

// Token: the tokeniser's output, mirroring org/jsoup/parser/Token.

type TokenType int

const (
	TokDoctype TokenType = iota
	TokStartTag
	TokEndTag
	TokComment
	TokCharacter
	TokEOF
	TokXmlDecl
)

type Token struct {
	typ         TokenType
	name        string
	normalName  string
	attrs       *Attributes
	selfClosing bool

	// doctype
	pubSysKey         string
	hasPubSysKey      bool
	publicID          string
	systemID          string
	hasPublicID       bool
	hasSystemID       bool
	internalSubset    string
	sawInternalSubset bool
	forceQuirks       bool

	// comment / character
	data    string
	bogus   bool
	hasNull bool
	isCData bool

	// processing instruction
	isPI   bool
	target string

	// XmlDecl
	isDeclaration bool
}

func newCharToken() *Token { return &Token{typ: TokCharacter} }

func (t *Token) reset() {
	if t.typ == TokCharacter {
		t.data = ""
		t.hasNull = false
	}
}

func (t *Token) isStartTag() bool  { return t.typ == TokStartTag }
func (t *Token) isEndTag() bool    { return t.typ == TokEndTag }
func (t *Token) isComment() bool   { return t.typ == TokComment }
func (t *Token) isCharacter() bool { return t.typ == TokCharacter }
func (t *Token) isDoctype() bool   { return t.typ == TokDoctype }
func (t *Token) isEOF() bool       { return t.typ == TokEOF }

func (t *Token) hasAttributes() bool { return t.attrs != nil && t.attrs.size() > 0 }

func (t *Token) hasAttributeIgnoreCase(key string) bool {
	return t.attrs != nil && t.attrs.hasKeyIgnoreCase(key)
}

func (t *Token) appendTagName(s string) {
	s = strings.ReplaceAll(s, "\x00", replacementStr)
	t.name += s
	t.normalName = asciiLower(t.name)
}

func (t *Token) appendTagNameRune(c rune) {
	t.appendTagName(string(c))
}

func (t *Token) normalizeNulls(replace bool) {
	if !t.hasNull {
		return
	}
	if replace {
		t.data = strings.ReplaceAll(t.data, "\x00", replacementStr)
	} else {
		t.data = strings.ReplaceAll(t.data, "\x00", "")
	}
	t.hasNull = false
}
