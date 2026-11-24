// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "strings"

const eofRune rune = -1

// Reader mirrors org/jsoup/parser/CharacterReader over the whole input.
type Reader struct {
	buf  []rune
	pos  int
	mark int
}

func newReader(s string) *Reader {
	return &Reader{buf: []rune(s), mark: -1}
}

func (r *Reader) readFully() bool { return true }

func (r *Reader) isEmpty() bool { return r.pos >= len(r.buf) }

func (r *Reader) current() rune {
	if r.pos < 0 || r.pos >= len(r.buf) {
		return eofRune
	}
	return r.buf[r.pos]
}

func (r *Reader) consume() rune {
	c := r.current()
	r.pos++
	return c
}

func (r *Reader) unconsume() { r.pos-- }

func (r *Reader) advance() { r.pos++ }

func (r *Reader) posP() int {
	if r.pos > len(r.buf) {
		return len(r.buf)
	}
	return r.pos
}

func (r *Reader) markPos() { r.mark = r.pos }

func (r *Reader) unmark() { r.mark = -1 }

func (r *Reader) rewindToMark() {
	if r.mark < 0 {
		return
	}
	r.pos = r.mark
	r.mark = -1
}

func (r *Reader) matches(c rune) bool {
	return !r.isEmpty() && r.current() == c
}

func (r *Reader) matchesStr(seq string) bool {
	rs := []rune(seq)
	if len(rs) > len(r.buf)-r.pos {
		return false
	}
	for i, c := range rs {
		if r.buf[r.pos+i] != c {
			return false
		}
	}
	return true
}

func (r *Reader) matchesIgnoreCase(seq string) bool {
	rs := []rune(seq)
	if len(rs) > len(r.buf)-r.pos {
		return false
	}
	for i, c := range rs {
		target := r.buf[r.pos+i]
		if c == target {
			continue
		}
		if asciiLowerRune(c) != asciiLowerRune(target) {
			return false
		}
	}
	return true
}

func (r *Reader) containsIgnoreCase(seq string) bool {
	rs := []rune(seq)
	for scan := r.pos; scan <= len(r.buf)-len(rs); scan++ {
		match := true
		for i, c := range rs {
			if asciiLowerRune(r.buf[scan+i]) != asciiLowerRune(c) {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func (r *Reader) matchesAny(chars ...rune) bool {
	if r.isEmpty() {
		return false
	}
	c := r.current()
	for _, seek := range chars {
		if seek == c {
			return true
		}
	}
	return false
}

func (r *Reader) matchesAsciiAlpha() bool {
	if r.isEmpty() {
		return false
	}
	return isAsciiLetter(r.current())
}

func (r *Reader) matchesDigit() bool {
	if r.isEmpty() {
		return false
	}
	return r.current() >= '0' && r.current() <= '9'
}

func (r *Reader) matchConsume(seq string) bool {
	if r.matchesStr(seq) {
		r.pos += len([]rune(seq))
		return true
	}
	return false
}

func (r *Reader) matchConsumeIgnoreCase(seq string) bool {
	if r.matchesIgnoreCase(seq) {
		r.pos += len([]rune(seq))
		return true
	}
	return false
}

func (r *Reader) nextIndexOf(c rune) int {
	for i := r.pos; i < len(r.buf); i++ {
		if r.buf[i] == c {
			return i - r.pos
		}
	}
	return -1
}

func (r *Reader) nextIndexOfStr(seq string) int {
	rs := []rune(seq)
	if len(rs) == 0 {
		return 0
	}
	start := rs[0]
	for off := r.pos; off < len(r.buf); off++ {
		if r.buf[off] != start {
			continue
		}
		if off+len(rs) <= len(r.buf) {
			match := true
			for j := 1; j < len(rs); j++ {
				if r.buf[off+j] != rs[j] {
					match = false
					break
				}
			}
			if match {
				return off - r.pos
			}
		}
	}
	return -1
}

func (r *Reader) consumeTo(c rune) string {
	off := r.nextIndexOf(c)
	if off != -1 {
		s := string(r.buf[r.pos : r.pos+off])
		r.pos += off
		return s
	}
	return r.consumeToEnd()
}

func (r *Reader) consumeToStr(seq string) string {
	off := r.nextIndexOfStr(seq)
	if off != -1 {
		s := string(r.buf[r.pos : r.pos+off])
		r.pos += off
		return s
	}
	if len(r.buf)-r.pos < len([]rune(seq)) {
		return r.consumeToEnd()
	}
	end := len(r.buf) - len([]rune(seq)) + 1
	s := string(r.buf[r.pos:end])
	r.pos = end
	return s
}

func (r *Reader) consumeToAny(chars ...rune) string {
	start := r.pos
	for r.pos < len(r.buf) {
		c := r.buf[r.pos]
		stop := false
		for _, seek := range chars {
			if c == seek {
				stop = true
				break
			}
		}
		if stop {
			break
		}
		r.pos++
	}
	return string(r.buf[start:r.pos])
}

func (r *Reader) consumeMatching(pred func(rune) bool, maxLength int) string {
	start := r.pos
	for r.pos < len(r.buf) && (maxLength == -1 || r.pos-start < maxLength) && pred(r.buf[r.pos]) {
		r.pos++
	}
	return string(r.buf[start:r.pos])
}

func (r *Reader) consumeWhitespace() string {
	return r.consumeMatching(isWhitespaceRune, -1)
}

func (r *Reader) consumeData() string {
	return r.consumeToAny('&', '<', 0)
}

func (r *Reader) consumeAttributeQuoted(single bool) string {
	quote := '"'
	if single {
		quote = '\''
	}
	return r.consumeToAny(0, '&', quote)
}

func (r *Reader) consumeRawData() string {
	return r.consumeToAny('<', 0)
}

func (r *Reader) consumeTagName() string {
	start := r.pos
	for r.pos < len(r.buf) {
		switch r.buf[r.pos] {
		case '\t', '\n', '\r', '\f', ' ', '/', '>':
			return string(r.buf[start:r.pos])
		}
		r.pos++
	}
	return string(r.buf[start:r.pos])
}

func (r *Reader) consumeToEnd() string {
	s := string(r.buf[r.pos:])
	r.pos = len(r.buf)
	return s
}

func (r *Reader) consumeLetterSequence() string {
	return r.consumeMatching(isAsciiLetter, -1)
}

func (r *Reader) consumeLetterThenDigitSequence() string {
	start := r.pos
	for r.pos < len(r.buf) && isAsciiLetter(r.buf[r.pos]) {
		r.pos++
	}
	for r.pos < len(r.buf) && r.buf[r.pos] >= '0' && r.buf[r.pos] <= '9' {
		r.pos++
	}
	return string(r.buf[start:r.pos])
}

func (r *Reader) consumeHexSequence() string {
	return r.consumeMatching(isHexDigit, -1)
}

func (r *Reader) consumeDigitSequence() string {
	return r.consumeMatching(func(c rune) bool { return c >= '0' && c <= '9' }, -1)
}

func isAsciiLetter(c rune) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

func isHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isDigit(c rune) bool { return c >= '0' && c <= '9' }

func isWhitespaceRune(c rune) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
}

func asciiLowerRune(c rune) rune {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}

func asciiLower(s string) string {
	hasUpper := false
	for i := range s {
		if s[i] >= 'A' && s[i] <= 'Z' {
			hasUpper = true
			break
		}
	}
	if !hasUpper {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s))
	for _, c := range s {
		sb.WriteRune(asciiLowerRune(c))
	}
	return sb.String()
}

func isBlank(s string) bool {
	for _, c := range s {
		if !isWhitespaceRune(c) {
			return false
		}
	}
	return true
}

func inList(needle string, haystack []string) bool {
	for _, h := range haystack {
		if h == needle {
			return true
		}
	}
	return false
}
