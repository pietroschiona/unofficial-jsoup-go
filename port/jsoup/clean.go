// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

// Port of org.jsoup.safety.Safelist and org.jsoup.safety.Cleaner.
//
// The stdio seam (modules/jsoup/source/driver/Clean.java) calls Jsoup.clean(html,
// Safelist.<profilo>()): the input is a body fragment with an empty base URI, and
// the result is the cleaned body serialised with the default OutputSettings
// (prettyPrint = true). This file mirrors that path byte for byte.

import (
	"net/url"
	"strings"
)

// ---------------- Safelist ----------------

// Safelist mirrors org.jsoup.safety.Safelist. Tag and attribute keys are held in
// ASCII lower case, as TagName/AttributeKey.valueOf do.
type Safelist struct {
	tagNames              map[string]bool
	attributes            map[string]map[string]bool
	enforcedAttributes    map[string]map[string]string
	protocols             map[string]map[string]map[string]bool
	preserveRelativeLinks bool
}

func newSafelist() *Safelist {
	return &Safelist{
		tagNames:           make(map[string]bool),
		attributes:         make(map[string]map[string]bool),
		enforcedAttributes: make(map[string]map[string]string),
		protocols:          make(map[string]map[string]map[string]bool),
	}
}

// SafelistNone mirrors Safelist.none().
func SafelistNone() *Safelist { return newSafelist() }

// SafelistSimpleText mirrors Safelist.simpleText().
func SafelistSimpleText() *Safelist {
	return newSafelist().AddTags("b", "em", "i", "strong", "u")
}

// SafelistBasic mirrors Safelist.basic().
func SafelistBasic() *Safelist {
	return newSafelist().
		AddTags(
			"a", "b", "blockquote", "br", "cite", "code", "dd", "dl", "dt", "em",
			"i", "li", "ol", "p", "pre", "q", "small", "span", "strike", "strong", "sub",
			"sup", "u", "ul").
		AddAttributes("a", "href").
		AddAttributes("blockquote", "cite").
		AddAttributes("q", "cite").
		AddProtocols("a", "href", "ftp", "http", "https", "mailto").
		AddProtocols("blockquote", "cite", "http", "https").
		AddProtocols("cite", "cite", "http", "https").
		AddEnforcedAttribute("a", "rel", "nofollow")
}

// SafelistBasicWithImages mirrors Safelist.basicWithImages().
func SafelistBasicWithImages() *Safelist {
	return SafelistBasic().
		AddTags("img").
		AddAttributes("img", "align", "alt", "height", "src", "title", "width").
		AddProtocols("img", "src", "http", "https")
}

// SafelistRelaxed mirrors Safelist.relaxed().
func SafelistRelaxed() *Safelist {
	return newSafelist().
		AddTags(
			"a", "b", "blockquote", "br", "caption", "cite", "code", "col",
			"colgroup", "dd", "div", "dl", "dt", "em", "h1", "h2", "h3", "h4", "h5", "h6",
			"i", "img", "li", "ol", "p", "pre", "q", "small", "span", "strike", "strong",
			"sub", "sup", "table", "tbody", "td", "tfoot", "th", "thead", "tr", "u",
			"ul").
		AddAttributes("a", "href", "title").
		AddAttributes("blockquote", "cite").
		AddAttributes("col", "span", "width").
		AddAttributes("colgroup", "span", "width").
		AddAttributes("img", "align", "alt", "height", "src", "title", "width").
		AddAttributes("ol", "start", "type").
		AddAttributes("q", "cite").
		AddAttributes("table", "summary", "width").
		AddAttributes("td", "abbr", "axis", "colspan", "rowspan", "width").
		AddAttributes(
			"th", "abbr", "axis", "colspan", "rowspan", "scope",
			"width").
		AddAttributes("ul", "type").
		AddProtocols("a", "href", "ftp", "http", "https", "mailto").
		AddProtocols("blockquote", "cite", "http", "https").
		AddProtocols("cite", "cite", "http", "https").
		AddProtocols("img", "src", "http", "https").
		AddProtocols("q", "cite", "http", "https")
}

// AddTags mirrors Safelist.addTags.
func (s *Safelist) AddTags(tags ...string) *Safelist {
	for _, tagName := range tags {
		s.tagNames[asciiLower(tagName)] = true
	}
	return s
}

// AddAttributes mirrors Safelist.addAttributes.
func (s *Safelist) AddAttributes(tag string, attributes ...string) *Safelist {
	s.AddTags(tag)
	key := asciiLower(tag)
	set := s.attributes[key]
	if set == nil {
		set = make(map[string]bool)
		s.attributes[key] = set
	}
	for _, a := range attributes {
		set[asciiLower(a)] = true
	}
	return s
}

// AddEnforcedAttribute mirrors Safelist.addEnforcedAttribute.
func (s *Safelist) AddEnforcedAttribute(tag, attribute, value string) *Safelist {
	tagKey := asciiLower(tag)
	s.tagNames[tagKey] = true
	m := s.enforcedAttributes[tagKey]
	if m == nil {
		m = make(map[string]string)
		s.enforcedAttributes[tagKey] = m
	}
	m[asciiLower(attribute)] = value
	return s
}

// AddProtocols mirrors Safelist.addProtocols.
func (s *Safelist) AddProtocols(tag, attribute string, protocols ...string) *Safelist {
	tagKey := asciiLower(tag)
	attrMap := s.protocols[tagKey]
	if attrMap == nil {
		attrMap = make(map[string]map[string]bool)
		s.protocols[tagKey] = attrMap
	}
	attrKey := asciiLower(attribute)
	set := attrMap[attrKey]
	if set == nil {
		set = make(map[string]bool)
		attrMap[attrKey] = set
	}
	for _, p := range protocols {
		set[p] = true
	}
	return s
}

// IsSafeTag mirrors Safelist.isSafeTag.
func (s *Safelist) IsSafeTag(tag string) bool {
	return s.tagNames[asciiLower(tag)]
}

// IsSafeAttribute mirrors Safelist.isSafeAttribute. The element is only needed
// for absUrl resolution; with the empty base URI used by the seam, the attribute
// value is enough.
func (s *Safelist) IsSafeAttribute(tagName string, el *Node, attr Attr) bool {
	tag := asciiLower(tagName)
	key := asciiLower(attr.key)

	if okSet, ok := s.attributes[tag]; ok && okSet[key] {
		if attrProts, ok := s.protocols[tag]; ok {
			prots, defined := attrProts[key]
			if !defined {
				return true
			}
			return s.isSafeProtocol(s.getProtocolValue(attr), prots)
		}
		return true
	}
	if enforced, ok := s.enforcedAttributes[tag]; ok {
		if value, ok := enforced[key]; ok {
			return value == attr.val
		}
	}
	return tag != ":all" && s.IsSafeAttribute(":all", el, attr)
}

func (s *Safelist) getProtocolValue(attr Attr) string {
	value := resolveURL(attr.val)
	if value == "" && !hasHTTPScheme(attr.val) {
		value = attr.val
	}
	return value
}

func (s *Safelist) isSafeProtocol(value string, protocols map[string]bool) bool {
	for protocol := range protocols {
		if protocol == "#" {
			if isValidAnchor(value) {
				return true
			}
			continue
		}
		lc := strings.ToLower(value)
		if strings.HasPrefix(lc, protocol) &&
			len(lc) > len(protocol) &&
			lc[len(protocol)] == ':' {
			return true
		}
	}
	return false
}

func isValidAnchor(value string) bool {
	if !strings.HasPrefix(value, "#") {
		return false
	}
	for _, r := range value {
		if isWhitespaceRune(r) {
			return false
		}
	}
	return true
}

// ShouldAbsURL mirrors Safelist.shouldAbsUrl(String, String).
func (s *Safelist) ShouldAbsURL(tagName, attrKey string) bool {
	if s.preserveRelativeLinks {
		return false
	}
	return s.shouldAbsURLKeys(asciiLower(tagName), asciiLower(attrKey))
}

func (s *Safelist) shouldAbsURLKeys(tag, key string) bool {
	if allowedAttrs, ok := s.attributes[tag]; ok && allowedAttrs[key] {
		if protocolsByAttr, ok := s.protocols[tag]; ok {
			_, defined := protocolsByAttr[key]
			return defined
		}
		return false
	}
	if enforcedAttrs, ok := s.enforcedAttributes[tag]; ok {
		if _, ok := enforcedAttrs[key]; ok {
			return false
		}
	}
	return tag != ":all" && s.shouldAbsURLKeys(":all", key)
}

// GetEnforcedAttributes mirrors Safelist.getEnforcedAttributes.
func (s *Safelist) GetEnforcedAttributes(tagName string) []Attr {
	var attrs []Attr
	if m, ok := s.enforcedAttributes[asciiLower(tagName)]; ok {
		for key, value := range m {
			attrs = append(attrs, Attr{key: key, val: value, hasVal: true})
		}
	}
	return attrs
}

// ---------------- URL resolution ----------------

// resolveURL mirrors StringUtil.resolve(base, rel) with the empty base URI that
// Jsoup.clean(bodyHtml, safelist) uses.
func resolveURL(rel string) string {
	rel = stripControlChars(rel)
	if u, err := url.Parse(rel); err == nil && u.Scheme != "" {
		if isHTTPScheme(u.Scheme) {
			if u.Host == "" {
				return ""
			}
			u.Scheme = asciiLower(u.Scheme)
			u.Host = asciiLower(u.Host)
			return u.String()
		}
		// Non-HTTP schemes (mailto, javascript, data, tel, ...) come back as-is:
		// Java either has a handler (toExternalForm) or falls into the
		// validUriScheme branch, and both yield the original string.
		return rel
	}
	if validURIScheme(rel) && !hasHTTPScheme(rel) {
		return rel
	}
	return ""
}

func validURIScheme(s string) bool {
	if s == "" || !isAsciiLetter(rune(s[0])) {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if c == ':' {
			return true
		}
		if !isAsciiLetter(rune(c)) && !isDigit(rune(c)) && c != '+' && c != '-' && c != '.' {
			return false
		}
	}
	return false
}

func hasHTTPScheme(value string) bool {
	colon := strings.IndexByte(value, ':')
	return colon > 0 && isHTTPScheme(value[:colon])
}

func isHTTPScheme(scheme string) bool {
	return strings.EqualFold(scheme, "http") || strings.EqualFold(scheme, "https")
}

func stripControlChars(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			continue
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// ---------------- Cleaner ----------------

// Cleaner mirrors org.jsoup.safety.Cleaner.
type Cleaner struct {
	safelist *Safelist
}

// NewCleaner mirrors new Cleaner(Safelist).
func NewCleaner(safelist *Safelist) *Cleaner { return &Cleaner{safelist: safelist} }

// CleanHTML mirrors Jsoup.clean(html, Safelist): parse the fragment, copy the
// safe nodes into a new body, and serialise that body's inner HTML with the
// default (pretty-printing) output settings.
func CleanHTML(raw []byte, safelist *Safelist) string {
	doc := ParseDocument(raw)
	dirtyBody := doc.findBody()
	cleanBody := &Node{kind: nkElement, tag: tagFor("body", "body", nsHTML)}
	Cleaner := NewCleaner(safelist)
	discarded := 0
	Cleaner.copySafeNodes(dirtyBody, cleanBody, &discarded)
	return prettyInnerHTML(cleanBody)
}

func (c *Cleaner) copySafeNodes(source, destination *Node, discarded *int) {
	for _, child := range source.children {
		switch child.kind {
		case nkElement:
			if c.safelist.IsSafeTag(child.normalName()) {
				dest, n := c.createSafeElement(child)
				destination.appendChild(dest)
				*discarded += n
				c.copySafeNodes(child, dest, discarded)
			} else {
				*discarded++
				c.copySafeNodes(child, destination, discarded)
			}
		case nkText:
			destination.appendChild(newText(child.value))
		case nkData:
			if child.parent != nil && child.parent.isElement() &&
				c.safelist.IsSafeTag(child.parent.normalName()) {
				destination.appendChild(newData(child.value))
			} else {
				*discarded++
			}
		default:
			*discarded++
		}
	}
}

func (c *Cleaner) createSafeElement(sourceEl *Node) (*Node, int) {
	sourceTag := sourceEl.tag.tagName
	destAttrs := &Attributes{}
	numDiscarded := 0
	if sourceEl.attrs != nil {
		for _, attr := range sourceEl.attrs.list {
			if c.safelist.IsSafeAttribute(sourceTag, sourceEl, attr) {
				value := attr.val
				if c.safelist.ShouldAbsURL(sourceTag, attr.key) {
					value = resolveURL(attr.val)
				}
				destAttrs.put(attr.key, value)
			} else {
				numDiscarded++
			}
		}
	}
	for _, enforced := range c.safelist.GetEnforcedAttributes(sourceTag) {
		destAttrs.removeIgnoreCase(enforced.key)
		destAttrs.put(enforced.key, enforced.val)
	}
	dest := &Node{kind: nkElement, tag: sourceEl.tag, attrs: destAttrs}
	return dest, numDiscarded
}

// ---------------- pretty printing ----------------

// prettyInnerHTML mirrors Element.html(): serialise the children of el with the
// Pretty printer (default OutputSettings, prettyPrint = true) and trim the
// result.
func prettyInnerHTML(el *Node) string {
	if el.tag != nil && el.tag.namespace == nsHTML && el.tag.isEmpty() {
		return ""
	}
	if len(el.children) == 0 {
		return ""
	}
	var sb strings.Builder
	p := &prettyPrinter{root: el.children[0], sb: &sb}
	for _, child := range el.children {
		p.traverse(child, 0)
	}
	return trimASCII(sb.String())
}

type prettyPrinter struct {
	root               *Node
	sb                 *strings.Builder
	preserveWhitespace bool
}

// traverse mirrors NodeTraversor: head, children, tail.
func (p *prettyPrinter) traverse(node *Node, depth int) {
	skipChildren := p.head(node, depth)
	if !skipChildren {
		for _, child := range node.children {
			p.traverse(child, depth+1)
		}
	}
	p.tail(node, depth)
}

func (p *prettyPrinter) head(node *Node, depth int) bool {
	switch node.kind {
	case nkText:
		p.addText(node, 0, depth)
	case nkElement:
		p.addHead(node, depth)
		return node.tag.namespace == nsHTML && node.tag.isEmpty()
	default:
		p.addNode(node, depth)
	}
	return false
}

func (p *prettyPrinter) tail(node *Node, depth int) {
	if node.kind == nkElement {
		p.addTail(node, depth)
	}
}

func (p *prettyPrinter) addHead(el *Node, depth int) {
	if p.shouldIndent(el) {
		p.indent(depth)
	}
	writeElementStart(p.sb, el)
	if el.tag.options&tagPreserveWhitespace != 0 {
		p.preserveWhitespace = true
	}
}

func (p *prettyPrinter) addTail(el *Node, depth int) {
	if p.shouldIndent(p.nextNonBlank(el.firstChild())) {
		p.indent(depth)
	}
	if len(el.children) > 0 {
		p.sb.WriteString("</")
		p.sb.WriteString(el.tag.tagName)
		p.sb.WriteByte('>')
	}
	if p.preserveWhitespace && el.tag.options&tagPreserveWhitespace != 0 {
		keep := false
		for parent := el.parent; parent != nil; parent = parent.parent {
			if parent.kind == nkElement && parent.tag.options&tagPreserveWhitespace != 0 {
				keep = true
				break
			}
		}
		if !keep {
			p.preserveWhitespace = false
		}
	}
}

func (p *prettyPrinter) addNode(node *Node, depth int) {
	if p.shouldIndent(node) {
		p.indent(depth)
	}
	writeLeaf(p.sb, node)
}

func (p *prettyPrinter) addText(node *Node, textOptions, depth int) {
	if !p.preserveWhitespace {
		textOptions |= escNormalise
		textOptions = p.textTrim(node, textOptions)
		if !isBlank(node.value) && p.isBlockEl(node.parent) && p.shouldIndent(node) {
			p.indent(depth)
		}
	}
	escapeHTML(p.sb, node.value, escForText|textOptions)
}

func (p *prettyPrinter) textTrim(node *Node, options int) int {
	if !p.isBlockEl(node.parent) {
		return options
	}
	prev, next := siblingAt(node, -1), siblingAt(node, 1)

	// if previous is not an inline element
	if !(prev != nil && prev.kind == nkElement && !p.isBlockEl(prev)) {
		if prev == nil || (prev.kind != nkText && p.shouldIndent(prev)) {
			options |= escTrimLeading
		}
	}
	if next == nil || (next.kind != nkText && p.shouldIndent(next)) {
		options |= escTrimTrailing
	} else {
		next = p.nextNonBlank(next)
		if next != nil && next.kind == nkText {
			for _, r := range next.value {
				if isWhitespaceRune(r) {
					options |= escTrimTrailing
				}
				break
			}
		}
	}
	return options
}

func (p *prettyPrinter) indent(depth int) {
	width := depth * 1 // indentAmount default
	if width > 30 {    // maxPaddingWidth default
		width = 30
	}
	p.sb.WriteByte('\n')
	for i := 0; i < width; i++ {
		p.sb.WriteByte(' ')
	}
}

func (p *prettyPrinter) shouldIndent(node *Node) bool {
	if node == nil || node == p.root || p.preserveWhitespace || isBlankText(node) {
		return false
	}
	if p.isBlockEl(node) {
		return true
	}
	prev := p.previousNonblank(node)
	if p.isBlockEl(prev) {
		return true
	}
	parent := node.parent
	if !p.isBlockEl(parent) ||
		(parent != nil && parent.kind == nkElement && parent.tag.options&tagInlineContainer != 0) ||
		!p.hasNonTextNodes(parent) {
		return false
	}
	return prev == nil ||
		(prev.kind != nkText && (p.isBlockEl(prev) || prev.kind != nkElement))
}

func (p *prettyPrinter) isBlockEl(node *Node) bool {
	if node == nil || node.kind != nkElement {
		return false
	}
	if node.tag.normalName == "br" {
		return true // give <br> a newline; actually an inline tag
	}
	if node.tag.options&tagBlock != 0 {
		return true
	}
	if !node.tag.isKnownTag() {
		if node.parent != nil && node.parent.kind == nkDocument {
			return true
		}
		return p.hasChildBlocks(node)
	}
	return false
}

func (p *prettyPrinter) hasChildBlocks(el *Node) bool {
	count := 0
	for _, child := range el.children {
		if child.kind != nkElement {
			continue
		}
		if count >= 5 {
			break
		}
		if child.tag.options&tagBlock != 0 || !child.tag.isKnownTag() {
			return true
		}
		count++
	}
	return false
}

func (p *prettyPrinter) hasNonTextNodes(el *Node) bool {
	if el == nil {
		return false
	}
	count := 0
	for _, child := range el.children {
		if count >= 5 {
			break
		}
		if child.kind != nkText {
			return true
		}
		count++
	}
	return false
}

func (p *prettyPrinter) previousNonblank(node *Node) *Node {
	prev := siblingAt(node, -1)
	for isBlankText(prev) {
		prev = siblingAt(prev, -1)
	}
	return prev
}

func (p *prettyPrinter) nextNonBlank(node *Node) *Node {
	for isBlankText(node) {
		node = siblingAt(node, 1)
	}
	return node
}

func isBlankText(node *Node) bool {
	return node != nil && node.kind == nkText && isBlank(node.value)
}

// siblingAt returns the sibling of node at offset -1 or +1, or nil.
func siblingAt(node *Node, offset int) *Node {
	if node == nil || node.parent == nil {
		return nil
	}
	children := node.parent.children
	for i, child := range children {
		if child == node {
			j := i + offset
			if j < 0 || j >= len(children) {
				return nil
			}
			return children[j]
		}
	}
	return nil
}

// writeLeaf mirrors the non-element branches of writeNode.
func writeLeaf(sb *strings.Builder, n *Node) {
	switch n.kind {
	case nkText:
		escapeHTML(sb, n.value, escForText)
	case nkCData:
		sb.WriteString("<![CDATA[")
		sb.WriteString(n.value)
		sb.WriteString("]]>")
	case nkData:
		sb.WriteString(n.value)
	case nkComment:
		sb.WriteString("<!--")
		sb.WriteString(n.value)
		sb.WriteString("-->")
	case nkPI:
		sb.WriteString("<?")
		sb.WriteString(n.target)
		if n.value != "" {
			sb.WriteByte(' ')
			sb.WriteString(n.value)
		}
		sb.WriteString("?>")
	case nkDoctype:
		writeDoctype(sb, n)
	}
}

// trimASCII mirrors java.lang.String.trim: strip chars <= U+0020 at both ends.
func trimASCII(s string) string {
	start := 0
	for start < len(s) && s[start] <= ' ' {
		start++
	}
	end := len(s)
	for end > start && s[end-1] <= ' ' {
		end--
	}
	return s[start:end]
}

// put mirrors Attributes.put(key, value): update in place or append.
func (a *Attributes) put(key, value string) {
	for i := range a.list {
		if a.list[i].key == key {
			a.list[i].val = value
			a.list[i].hasVal = true
			return
		}
	}
	a.add(key, value, true)
}

// removeIgnoreCase mirrors Attributes.removeIgnoreCase for a single key.
func (a *Attributes) removeIgnoreCase(key string) {
	out := a.list[:0]
	for _, at := range a.list {
		if !strings.EqualFold(at.key, key) {
			out = append(out, at)
		}
	}
	a.list = out
}
