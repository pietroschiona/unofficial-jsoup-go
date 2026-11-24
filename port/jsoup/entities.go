// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import (
	"sort"
	"strconv"
	"strings"
)

// Entities: escape / unescape tables, transcribed from org/jsoup/nodes/Entities.java.

const (
	escForText      = 0x1
	escForAttribute = 0x2
	escNormalise    = 0x4
	escTrimLeading  = 0x8
	escTrimTrailing = 0x10
)

type entityTable struct {
	byName   map[string][2]rune
	codeKeys []int32
	nameVals []string
}

func digit36(c byte) int32 {
	switch {
	case c >= '0' && c <= '9':
		return int32(c - '0')
	case c >= 'a' && c <= 'z':
		return int32(c-'a') + 10
	case c >= 'A' && c <= 'Z':
		return int32(c-'A') + 10
	}
	return -1
}

func parseRadix36(s string) int32 {
	var v int32
	for i := 0; i < len(s); i++ {
		d := digit36(s[i])
		if d < 0 {
			break
		}
		v = v*36 + d
	}
	return v
}

func loadEntityTable(data string, size int) *entityTable {
	t := &entityTable{
		byName:   make(map[string][2]rune, size),
		codeKeys: make([]int32, size),
		nameVals: make([]string, size),
	}
	i := 0
	for _, rec := range strings.Split(data, "&") {
		if rec == "" {
			continue
		}
		eq := strings.IndexByte(rec, '=')
		name := rec[:eq]
		rest := rec[eq+1:]
		cp1s := rest
		var cp2s string
		if comma := strings.IndexByte(rest, ','); comma >= 0 {
			cp1s = rest[:comma]
			after := rest[comma+1:]
			semi := strings.IndexByte(after, ';')
			cp2s = after[:semi]
			rest = after[semi+1:]
		} else {
			semi := strings.IndexByte(rest, ';')
			rest = rest[semi+1:]
		}
		cp1 := parseRadix36(cp1s)
		var cp2 rune
		if cp2s != "" {
			cp2 = rune(parseRadix36(cp2s))
		}
		index := int(parseRadix36(rest))
		t.byName[name] = [2]rune{rune(cp1), cp2}
		if index >= 0 && index < size {
			t.codeKeys[index] = cp1
			t.nameVals[index] = name
		}
		i++
	}
	return t
}

var (
	baseTable     *entityTable
	extendedTable *entityTable
	baseSorted    []string // base names, longest first
)

func initEntities() {
	if baseTable != nil {
		return
	}
	baseTable = loadEntityTable(basePoints, 106)
	extendedTable = loadEntityTable(fullPoints, 2125)
	baseSorted = make([]string, 0, len(baseTable.byName))
	for name := range baseTable.byName {
		baseSorted = append(baseSorted, name)
	}
	// stable sort: equal lengths keep the table order
	sort.SliceStable(baseSorted, func(a, b int) bool {
		return len(baseSorted[a]) > len(baseSorted[b])
	})
}

func isNamedEntity(name string) bool {
	initEntities()
	_, ok := extendedTable.byName[name]
	return ok
}

func isBaseNamedEntity(name string) bool {
	initEntities()
	_, ok := baseTable.byName[name]
	return ok
}

func codepointsForName(name string) []rune {
	initEntities()
	e, ok := extendedTable.byName[name]
	if !ok {
		return nil
	}
	if e[1] != 0 {
		return []rune{e[0], e[1]}
	}
	return []rune{e[0]}
}

func findEntityPrefix(input string) string {
	initEntities()
	for _, name := range baseSorted {
		if strings.HasPrefix(input, name) {
			return name
		}
	}
	return ""
}

func nameForCodepoint(t *entityTable, cp rune) string {
	keys := t.codeKeys
	v := int32(cp)
	idx := sort.Search(len(keys), func(i int) bool { return keys[i] >= v })
	if idx < len(keys) && keys[idx] == v {
		if idx < len(keys)-1 && keys[idx+1] == v {
			return t.nameVals[idx+1]
		}
		return t.nameVals[idx]
	}
	return ""
}

func canEncodeUtf(cp rune) bool {
	return cp < 0xD800 || cp > 0xDFFF
}

func appendEncoded(sb *strings.Builder, cp rune) {
	name := nameForCodepoint(baseTable, cp)
	if name != "" {
		sb.WriteByte('&')
		sb.WriteString(name)
		sb.WriteByte(';')
		return
	}
	sb.WriteString("&#x")
	sb.WriteString(strconv.FormatInt(int64(cp), 16))
	sb.WriteByte(';')
}

// escapeHTML mirrors Entities.escape with escape mode base and UTF-8 output.
// isValidXMLChar mirrors Entities.isValidXmlChar:
// #x9 | #xA | #xD | [#x20-#xD7FF] | [#xE000-#xFFFD] | [#x10000-#x10FFFF].
func isValidXMLChar(cp rune) bool {
	return cp == 0x9 || cp == 0xA || cp == 0xD ||
		(cp >= 0x20 && cp <= 0xD7FF) ||
		(cp >= 0xE000 && cp <= 0xFFFD) ||
		(cp >= 0x10000 && cp <= 0x10FFFF)
}

// escapeXML mirrors Entities.doEscape with EscapeMode.xhtml and a UTF-8
// charset: invalid XML chars are dropped, NBSP becomes &#xa0;, and other
// non-ASCII text is emitted raw.
func escapeXML(sb *strings.Builder, data string, options int) {
	for i := 0; i < len(data); {
		cp, w := nextCodepoint(data[i:])
		i += w
		if !isValidXMLChar(cp) {
			continue
		}
		switch cp {
		case '&':
			sb.WriteString("&amp;")
		case 0xA0:
			sb.WriteString("&#xa0;")
		case '<':
			sb.WriteString("&lt;")
		case '>':
			sb.WriteString("&gt;")
		case '"':
			if options&escForAttribute != 0 {
				sb.WriteString("&quot;")
			} else {
				sb.WriteRune(cp)
			}
		case '\'':
			// xhtml escapes apos only when both ForAttribute and ForText are set
			if options&escForAttribute != 0 && options&escForText != 0 {
				sb.WriteString("&#x27;")
			} else {
				sb.WriteRune(cp)
			}
		case 0x9, 0xA, 0xD:
			sb.WriteRune(cp)
		default:
			if cp < 0x20 {
				sb.WriteString("&#x")
				sb.WriteString(strconv.FormatInt(int64(cp), 16))
				sb.WriteByte(';')
			} else {
				sb.WriteRune(cp)
			}
		}
	}
}

func escapeHTML(sb *strings.Builder, data string, options int) {
	initEntities()
	lastWasWhite := false
	reachedNonWhite := false
	skipped := false
	for i := 0; i < len(data); {
		cp, w := nextCodepoint(data[i:])
		i += w
		if options&escNormalise != 0 {
			if isWhitespaceRune(cp) {
				if options&escTrimLeading != 0 && !reachedNonWhite {
					continue
				}
				if lastWasWhite {
					continue
				}
				if options&escTrimTrailing != 0 {
					skipped = true
					continue
				}
				sb.WriteByte(' ')
				lastWasWhite = true
				continue
			}
			lastWasWhite = false
			reachedNonWhite = true
			if skipped {
				sb.WriteByte(' ')
				skipped = false
			}
		}
		switch cp {
		case '&':
			sb.WriteString("&amp;")
		case 0xA0:
			sb.WriteString("&nbsp;")
		case '<':
			sb.WriteString("&lt;")
		case '>':
			sb.WriteString("&gt;")
		case '"':
			if options&escForAttribute != 0 {
				sb.WriteString("&quot;")
			} else {
				sb.WriteRune(cp)
			}
		case '\'':
			// jsoup escapes apos only when both ForAttribute and ForText are set
			if options&escForAttribute != 0 && options&escForText != 0 {
				sb.WriteString("&apos;")
			} else {
				sb.WriteRune(cp)
			}
		case 0x9, 0xA, 0xD:
			sb.WriteRune(cp)
		default:
			if cp < 0x20 || !canEncodeUtf(cp) {
				appendEncoded(sb, cp)
			} else {
				sb.WriteRune(cp)
			}
		}
	}
}
