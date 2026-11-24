// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import (
	"strings"
	"unicode/utf8"
)

// Surrogati isolati: rappresentazione interna.
//
// Java conserva un surrogato isolato nella String (un char 0xDCAD e' un char
// valido) e lo serializza come reference numerica. Go non ha una rune per
// 0xD800-0xDFFF, quindi lo teniamo nella stringa in WTF-8 (3 byte,
// E0|cp>>12, 0x80|cp>>6&0x3F, 0x80|cp&0x3F): vedi surrogate_test.go.
//
// writeCodepoint e' il rimpiazzo di strings.Builder.WriteRune per i codepoint
// che arrivano da una reference numerica: WriteRune scriverebbe U+FFFD.
func writeCodepoint(sb *strings.Builder, cp rune) {
	if cp >= 0xD800 && cp <= 0xDFFF {
		sb.WriteByte(byte(0xE0 | (cp >> 12)))
		sb.WriteByte(byte(0x80 | ((cp >> 6) & 0x3F)))
		sb.WriteByte(byte(0x80 | (cp & 0x3F)))
		return
	}
	sb.WriteRune(cp)
}

// codepointString e' writeCodepoint per chi accumula su stringa invece che su
// Builder. Nel caso comune resta string(cp), che per l'ASCII non alloca.
func codepointString(cp rune) string {
	if cp >= 0xD800 && cp <= 0xDFFF {
		var sb strings.Builder
		writeCodepoint(&sb, cp)
		return sb.String()
	}
	return string(cp)
}

// nextCodepoint decodifica il primo codepoint di s accettando anche la forma
// WTF-8 di un surrogato isolato, che utf8.DecodeRuneInString rifiuterebbe
// come RuneError da un byte. Restituisce la rune e la sua larghezza in byte.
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
