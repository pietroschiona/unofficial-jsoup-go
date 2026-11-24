// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "strings"

type Attr struct {
	key    string
	val    string
	hasVal bool // false means a null value (boolean attribute without a value)
}

// Attributes mirrors org/jsoup/nodes/Attributes: an ordered list, first occurrence wins on dedupe.
type Attributes struct {
	list []Attr
}

func (a *Attributes) size() int { return len(a.list) }

func (a *Attributes) add(key, val string, hasVal bool) {
	a.list = append(a.list, Attr{key: key, val: val, hasVal: hasVal})
}

func (a *Attributes) normalize() {
	for i := range a.list {
		a.list[i].key = asciiLower(a.list[i].key)
	}
}

// deduplicate removes later duplicates by case-insensitive key, keeping the first.
func (a *Attributes) deduplicate() int {
	dupes := 0
	for i := 0; i < len(a.list); i++ {
		keyI := a.list[i].key
		for j := i + 1; j < len(a.list); j++ {
			if strings.EqualFold(keyI, a.list[j].key) {
				dupes++
				a.list = append(a.list[:j], a.list[j+1:]...)
				j--
			}
		}
	}
	return dupes
}

func (a *Attributes) hasKey(key string) bool {
	for i := range a.list {
		if a.list[i].key == key {
			return true
		}
	}
	return false
}

func (a *Attributes) hasKeyIgnoreCase(key string) bool {
	for i := range a.list {
		if strings.EqualFold(a.list[i].key, key) {
			return true
		}
	}
	return false
}

func (a *Attributes) getIgnoreCase(key string) (string, bool) {
	for i := range a.list {
		if strings.EqualFold(a.list[i].key, key) {
			if !a.list[i].hasVal {
				return "", true
			}
			return a.list[i].val, true
		}
	}
	return "", false
}

func (a *Attributes) clone() *Attributes {
	c := &Attributes{list: make([]Attr, len(a.list))}
	copy(c.list, a.list)
	return c
}

func (a *Attributes) equals(o *Attributes) bool {
	if a == nil && o == nil {
		return true
	}
	if a == nil || o == nil {
		return false
	}
	if len(a.list) != len(o.list) {
		return false
	}
	for i := range a.list {
		key := a.list[i].key
		var here, there int
		for j := range a.list {
			if a.list[j].key == key && a.list[j].val == a.list[i].val && a.list[j].hasVal == a.list[i].hasVal {
				here++
			}
		}
		for j := range o.list {
			if o.list[j].key == key && o.list[j].val == a.list[i].val && o.list[j].hasVal == a.list[i].hasVal {
				there++
			}
		}
		if here != there {
			return false
		}
	}
	return true
}

var booleanAttributes = []string{
	"allowfullscreen", "async", "autofocus", "checked", "compact", "declare", "default", "defer", "disabled",
	"formnovalidate", "hidden", "inert", "ismap", "itemscope", "multiple", "muted", "nohref", "noresize",
	"noshade", "novalidate", "nowrap", "open", "readonly", "required", "reversed", "seamless", "selected",
	"sortable", "truespeed", "typemustmatch",
}

func isBooleanAttribute(key string) bool {
	return inList(asciiLower(key), booleanAttributes)
}

// getValidKeyHTML mirrors Attribute.getValidKey for HTML syntax: invalid character runs become "_".
func getValidKeyHTML(key string) string {
	if key == "" {
		return "_"
	}
	if validHTMLKey(key) {
		return key
	}
	var sb strings.Builder
	inRun := false
	for _, c := range key {
		if htmlKeyInvalid(c) {
			if !inRun {
				sb.WriteByte('_')
				inRun = true
			}
			continue
		}
		inRun = false
		sb.WriteRune(c)
	}
	if sb.Len() == 0 {
		return "_"
	}
	return sb.String()
}

func validHTMLKey(key string) bool {
	for _, c := range key {
		if htmlKeyInvalid(c) {
			return false
		}
	}
	return true
}

// htmlKeyInvalid: characters matched by the Java pattern [\x00-\x1f\x7f-\x9f \"'/=]+
func htmlKeyInvalid(c rune) bool {
	if c < 0x20 || (c >= 0x7f && c <= 0x9f) {
		return true
	}
	switch c {
	case ' ', '"', '\'', '/', '=':
		return true
	}
	return false
}

func shouldCollapseAttribute(key string, at Attr) bool {
	if !at.hasVal {
		return true
	}
	val := at.val
	if (val == "" || strings.EqualFold(val, key)) && isBooleanAttribute(key) {
		return true
	}
	return false
}

// isValidXMLKeyStart / isValidXMLKeyChar / isValidXMLKey mirror
// Attribute.isValidXmlKey: [a-zA-Z_:][-a-zA-Z0-9_:.]*
func isValidXMLKeyStart(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == ':'
}

func isValidXMLKeyChar(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') || c == '-' || c == '_' || c == ':' || c == '.'
}

func isValidXMLKey(key string) bool {
	if key == "" {
		return false
	}
	runes := []rune(key)
	if !isValidXMLKeyStart(runes[0]) {
		return false
	}
	for _, c := range runes[1:] {
		if !isValidXMLKeyChar(c) {
			return false
		}
	}
	return true
}

// getValidKeyXML mirrors Attribute.getValidKey(key, Syntax.xml): invalid runs
// are replaced with "_", and an invalid start is prefixed with "_".
func getValidKeyXML(key string) string {
	if key == "" {
		return "_"
	}
	if isValidXMLKey(key) {
		return key
	}
	var sb strings.Builder
	inInvalidRun := false
	for _, c := range key {
		if isValidXMLKeyChar(c) {
			sb.WriteRune(c)
			inInvalidRun = false
		} else if !inInvalidRun {
			sb.WriteByte('_')
			inInvalidRun = true
		}
	}
	out := sb.String()
	if runes := []rune(out); len(runes) > 0 && !isValidXMLKeyStart(runes[0]) {
		out = "_" + out
	}
	return out
}

// xml emits the leading space and key / value pair for XML output. XML never
// collapses boolean attributes, and always quotes.
func (at Attr) xml(sb *strings.Builder) {
	key := getValidKeyXML(at.key)
	sb.WriteByte(' ')
	sb.WriteString(key)
	sb.WriteString("=\"")
	escapeXML(sb, at.val, escForAttribute)
	sb.WriteByte('"')
}

func (a *Attributes) xml(sb *strings.Builder) {
	if a == nil {
		return
	}
	for _, at := range a.list {
		if strings.HasPrefix(at.key, "/") {
			continue // internal key, not emitted
		}
		at.xml(sb)
	}
}

// html emits the leading space and key / value pair, per Attribute.htmlNoValidate.
func (at Attr) html(sb *strings.Builder) {
	key := getValidKeyHTML(at.key)
	sb.WriteByte(' ')
	sb.WriteString(key)
	if !shouldCollapseAttribute(key, at) {
		sb.WriteString("=\"")
		escapeHTML(sb, at.val, escForAttribute)
		sb.WriteByte('"')
	}
}

func (a *Attributes) html(sb *strings.Builder) {
	if a == nil {
		return
	}
	for _, at := range a.list {
		at.html(sb)
	}
}
