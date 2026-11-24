// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "unicode/utf8"

// decodeUTF8 matches new String(bytes, StandardCharsets.UTF_8): malformed
// input becomes U+FFFD with the same sequence lengths the JDK decoder uses
// (sun.nio.cs.UTF_8.Decoder.malformedN), not Go's one-rune-per-byte.
func decodeUTF8(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	out := make([]rune, 0, len(b))
	for i := 0; i < len(b); {
		c := b[i]
		switch {
		case c < 0x80:
			out = append(out, rune(c))
			i++
		case c >= 0xC2 && c <= 0xDF:
			if i+1 >= len(b) {
				out = append(out, utf8.RuneError)
				i = len(b)
			} else if !isContinuationByte(b[i+1]) {
				out = append(out, utf8.RuneError)
				i++
			} else {
				out = append(out, rune(c&0x1F)<<6|rune(b[i+1]&0x3F))
				i += 2
			}
		case c >= 0xE0 && c <= 0xEF:
			rem := len(b) - i
			if rem < 3 {
				if rem > 1 && malformed3Start(c, b[i+1]) {
					i++
				} else {
					i = len(b)
				}
				out = append(out, utf8.RuneError)
				continue
			}
			b2, b3 := b[i+1], b[i+2]
			if malformed3(c, b2, b3) {
				out = append(out, utf8.RuneError)
				if (c == 0xE0 && b2&0xE0 == 0x80) || !isContinuationByte(b2) {
					i++
				} else {
					i += 2
				}
				continue
			}
			r := rune(c&0x0F)<<12 | rune(b2&0x3F)<<6 | rune(b3&0x3F)
			if r >= 0xD800 && r <= 0xDFFF {
				out = append(out, utf8.RuneError)
			} else {
				out = append(out, r)
			}
			i += 3
		case c >= 0xF0 && c <= 0xF7:
			rem := len(b) - i
			if rem < 4 {
				if c > 0xF4 {
					i++
				} else if rem > 1 && malformed4Start(c, b[i+1]) {
					i++
				} else if rem > 2 && !isContinuationByte(b[i+2]) {
					i += 2
				} else {
					i = len(b)
				}
				out = append(out, utf8.RuneError)
				continue
			}
			b2, b3, b4 := b[i+1], b[i+2], b[i+3]
			r := rune(c&0x07)<<18 | rune(b2&0x3F)<<12 | rune(b3&0x3F)<<6 | rune(b4&0x3F)
			if malformed4(b2, b3, b4) || r < 0x10000 || r > 0x10FFFF {
				out = append(out, utf8.RuneError)
				if c > 0xF4 || (c == 0xF0 && (b2 < 0x90 || b2 > 0xBF)) ||
					(c == 0xF4 && b2&0xF0 != 0x80) || !isContinuationByte(b2) {
					i++
				} else if !isContinuationByte(b3) {
					i += 2
				} else {
					i += 3
				}
				continue
			}
			out = append(out, r)
			i += 4
		default:
			out = append(out, utf8.RuneError)
			i++
		}
	}
	return string(out)
}

func isContinuationByte(b byte) bool { return b&0xC0 == 0x80 }

func malformed3Start(b1, b2 byte) bool {
	return (b1 == 0xE0 && b2&0xE0 == 0x80) || !isContinuationByte(b2)
}

func malformed3(b1, b2, b3 byte) bool {
	return (b1 == 0xE0 && b2&0xE0 == 0x80) || !isContinuationByte(b2) || !isContinuationByte(b3)
}

func malformed4Start(b1, b2 byte) bool {
	return (b1 == 0xF0 && (b2 < 0x90 || b2 > 0xBF)) ||
		(b1 == 0xF4 && b2&0xF0 != 0x80) || !isContinuationByte(b2)
}

func malformed4(b2, b3, b4 byte) bool {
	return !isContinuationByte(b2) || !isContinuationByte(b3) || !isContinuationByte(b4)
}
