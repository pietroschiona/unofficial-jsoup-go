// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import (
	"strings"
	"unicode/utf8"
)

// Lone surrogates: internal representation.
//
// Java keeps a lone surrogate in the String (a 0xDCAD char is a valid char)
// and serialises it as a numeric reference. Go has no rune for
// 0xD800-0xDFFF, so we keep it in the string as WTF-8 (3 bytes,
// E0|cp>>12, 0x80|cp>>6&0x3F, 0x80|cp&0x3F): see surrogate_test.go.
//
// writeCodepoint replaces strings.Builder.WriteRune for codepoints that come
// from a numeric reference: WriteRune would write U+FFFD.
func writeCodepoint(sb *strings.Builder, cp rune) {
	if cp >= 0xD800 && cp <= 0xDFFF {
		sb.WriteByte(byte(0xE0 | (cp >> 12)))
		sb.WriteByte(byte(0x80 | ((cp >> 6) & 0x3F)))
		sb.WriteByte(byte(0x80 | (cp & 0x3F)))
		return
	}
	sb.WriteRune(cp)
}

// codepointString is writeCodepoint for callers that accumulate into a string
// rather than a Builder. The common case stays string(cp), which does not
// allocate for ASCII.
func codepointString(cp rune) string {
	if cp >= 0xD800 && cp <= 0xDFFF {
		var sb strings.Builder
		writeCodepoint(&sb, cp)
		return sb.String()
	}
	return string(cp)
}

// nextCodepoint decodes the first codepoint of s, accepting the WTF-8 form of
// a lone surrogate too, which utf8.DecodeRuneInString would reject as a
// RuneError from a single byte. It returns the rune and its width in bytes.
func nextCodepoint(s string) (rune, int) {
	if s == "" {
		return 0, 0
	}
	if s[0] < utf8.RuneSelf {
		return rune(s[0]), 1
	}
	if len(s) >= 3 && s[0] == 0xED && s[1] >= 0xA0 && s[1] <= 0xBF && s[2] >= 0x80 && s[2] <= 0xBF {
		cp := rune(s[0]&0x0F)<<12 | rune(s[1]&0x3F)<<6 | rune(s[2]&0x3F)
		return cp, 3
	}
	return utf8.DecodeRuneInString(s)
}
