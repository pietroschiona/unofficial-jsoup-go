// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "strings"

// Node helpers required by the select port. They mirror the element/text accessors in
// org/jsoup/nodes/Element.java and Node.java; the libxml-style Node above only carries
// what the serializer needs.

// isElementNode reports whether n participates in the element stream. Document is an
// Element subclass in jsoup, so it is included.
func isElementNode(n *Node) bool {
	return n != nil && (n.kind == nkElement || n.kind == nkDocument)
}

func (n *Node) firstElementChild() *Node {
	for _, c := range n.children {
		if c.kind == nkElement {
			return c
		}
	}
	return nil
}

func (n *Node) lastElementChild() *Node {
	for i := len(n.children) - 1; i >= 0; i-- {
		if n.children[i].kind == nkElement {
			return n.children[i]
		}
	}
	return nil
}

func (n *Node) elementChildrenSize() int {
	count := 0
	for _, c := range n.children {
		if c.kind == nkElement {
			count++
		}
	}
	return count
}

// elementSiblingIndex is the index of n within its parent's element children.
func (n *Node) elementSiblingIndex() int {
	if n.parent == nil {
		return 0
	}
	index := 0
	for _, c := range n.parent.children {
		if c == n {
			return index
		}
		if c.kind == nkElement {
			index++
		}
	}
	return 0
}

func (n *Node) previousElementSibling() *Node {
	if n.parent == nil {
		return nil
	}
	var prev *Node
	for _, c := range n.parent.children {
		if c == n {
			return prev
		}
		if c.kind == nkElement {
			prev = c
		}
	}
	return nil
}

func (n *Node) nextElementSibling() *Node {
	if n.parent == nil {
		return nil
	}
	seen := false
	for _, c := range n.parent.children {
		if seen && c.kind == nkElement {
			return c
		}
		if c == n {
			seen = true
		}
	}
	return nil
}

func (n *Node) previousSibling() *Node {
	if n.parent == nil {
		return nil
	}
	var prev *Node
	for _, c := range n.parent.children {
		if c == n {
			return prev
		}
		prev = c
	}
	return nil
}

func (n *Node) nextSibling() *Node {
	if n.parent == nil {
		return nil
	}
	seen := false
	for _, c := range n.parent.children {
		if seen {
			return c
		}
		if c == n {
			seen = true
		}
	}
	return nil
}

func (n *Node) firstSibling() *Node {
	if n.parent == nil {
		return nil
	}
	if len(n.parent.children) == 0 {
		return nil
	}
	return n.parent.children[0]
}

func (n *Node) id() string {
	if n.attrs == nil {
		return ""
	}
	if v, ok := n.attrs.getIgnoreCase("id"); ok {
		return v
	}
	return ""
}

func (n *Node) hasAttrKey(key string) bool {
	return n.attrs != nil && n.attrs.hasKey(key)
}

func (n *Node) attrKey(key string) string {
	if n.attrs == nil {
		return ""
	}
	if v, ok := n.attrs.getIgnoreCase(key); ok {
		return v
	}
	return ""
}

// hasClass mirrors LegacyMatching.hasClass: ASCII case-insensitive class token match,
// but "a b" still matches a class attribute of exactly "a b".
func (n *Node) hasClass(name string) bool {
	if n.attrs == nil || len(n.attrs.list) == 0 || name == "" {
		return false
	}
	classes, ok := n.attrs.getIgnoreCase("class")
	if !ok {
		return false
	}
	if len(classes) < len(name) {
		return false
	}
	if len(classes) == len(name) {
		return strings.EqualFold(name, classes)
	}
	return matchesClassToken(classes, name)
}

func matchesClassToken(classes, name string) bool {
	for i := 0; i < len(classes); {
		for i < len(classes) && isAsciiWhitespace(classes[i]) {
			i++
		}
		start := i
		for i < len(classes) && !isAsciiWhitespace(classes[i]) {
			i++
		}
		if strings.EqualFold(classes[start:i], name) {
			return true
		}
	}
	return false
}

func isAsciiWhitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}

// wholeText is Element.wholeText: text nodes in document order, with <br> as a newline.
func wholeText(n *Node) string {
	var sb strings.Builder
	var walk func(*Node)
	walk = func(cur *Node) {
		switch cur.kind {
		case nkText:
			sb.WriteString(cur.value)
		case nkElement, nkDocument:
			if cur.kind == nkElement && cur.nameIs("br") {
				sb.WriteByte('\n')
				return
			}
			for _, c := range cur.children {
				walk(c)
			}
		}
	}
	walk(n)
	return sb.String()
}

// ownText is Element.ownText: direct text children, normalised and trimmed.
func ownText(n *Node) string {
	var sb strings.Builder
	for _, c := range n.children {
		switch c.kind {
		case nkText:
			appendNormalisedWhitespace(&sb, c.value)
		case nkElement:
			if c.nameIs("br") && !endsWithWhitespace(sb.String()) {
				sb.WriteByte(' ')
			}
		}
	}
	return strings.TrimSpace(sb.String())
}

// elementText is Element.text: descendant text, normalised and trimmed.
func elementText(n *Node) string {
	var sb strings.Builder
	appendNormalisedWhitespace(&sb, wholeText(n))
	return strings.TrimSpace(sb.String())
}

func appendNormalisedWhitespace(sb *strings.Builder, in string) {
	lastWasWhite := false
	for i := 0; i < len(in); i++ {
		c := in[i]
		if isAsciiWhitespace(c) {
			if lastWasWhite {
				continue
			}
			sb.WriteByte(' ')
			lastWasWhite = true
			continue
		}
		sb.WriteByte(c)
		lastWasWhite = false
	}
}

func endsWithWhitespace(s string) bool {
	if s == "" {
		return false
	}
	return isAsciiWhitespace(s[len(s)-1])
}

// normaliseWhitespace is StringUtil.normaliseWhitespace.
func normaliseWhitespace(s string) string {
	var sb strings.Builder
	appendNormalisedWhitespace(&sb, s)
	return sb.String()
}

func lowerCase(s string) string { return strings.ToLower(s) }
