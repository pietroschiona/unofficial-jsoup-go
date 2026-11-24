// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

// ParseDocument decodes the raw input and returns the parsed document node.
func ParseDocument(raw []byte) *Node {
	text := decodeUTF8(raw)
	tb := newTreeBuilder(text)
	tb.runParser()
	return tb.doc
}

// ParseHTML decodes the raw input and returns the serialised document, matching
// the stdio seam used by modules/jsoup/source/driver/Demo.java.
// ParseXML parses the raw input as XML and returns the serialised document,
// matching the stdio seam used by modules/jsoup/source/driver/Xml.java.
func ParseXML(raw []byte) string {
	return parseXML(raw)
}

func ParseHTML(raw []byte) string {
	text := decodeUTF8(raw)
	tb := newTreeBuilder(text)
	tb.runParser()
	return outerHTML(tb.doc)
}
