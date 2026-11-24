// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

// Tag: mirrors org/jsoup/parser/Tag.java options and the HTML defaults from TagSet.initHtmlDefault().

const (
	tagKnown              = 1
	tagVoid               = 1 << 1
	tagBlock              = 1 << 2
	tagInlineContainer    = 1 << 3
	tagSelfClose          = 1 << 4
	tagSeenSelfClose      = 1 << 5
	tagPreserveWhitespace = 1 << 6
	tagRcData             = 1 << 7
	tagData               = 1 << 8
)

const (
	optScope              = 1
	optListScope          = 1 << 1
	optButtonScope        = 1 << 2
	optTableScope         = 1 << 3
	optImpliedEnd         = 1 << 4
	optThoroughImpliedEnd = 1 << 5
	optSpecial            = 1 << 6
)

const (
	nsHTML   = "http://www.w3.org/1999/xhtml"
	nsMathML = "http://www.w3.org/1998/Math/MathML"
	nsSVG    = "http://www.w3.org/2000/svg"
)

type Tag struct {
	namespace     string
	tagName       string
	normalName    string
	options       int
	parserOptions int
}

func (t *Tag) isEmpty() bool              { return t.options&tagVoid != 0 }
func (t *Tag) isSelfClosing() bool        { return t.options&(tagSelfClose|tagVoid) != 0 }
func (t *Tag) isKnownTag() bool           { return t.options&tagKnown != 0 }
func (t *Tag) is(opt int) bool            { return t.options&opt != 0 }
func (t *Tag) hasParserOption(o int) bool { return t.parserOptions&o != 0 }

// textState: RCDATA elements get Rcdata, Data elements get Rawtext (script is special-cased by the builders).
func (t *Tag) textState() tokeniserState {
	if t.is(tagRcData) {
		return stRcdata
	}
	if t.is(tagData) {
		return stRawtext
	}
	return stNone
}

var (
	tagBlockTags = []string{
		"html", "head", "body", "frameset", "script", "noscript", "style", "meta", "link", "title", "frame",
		"noframes", "section", "nav", "aside", "hgroup", "header", "footer", "p", "h1", "h2", "h3", "h4", "h5",
		"h6", "dialog", "search",
		"ul", "ol", "pre", "div", "blockquote", "hr", "address", "figure", "figcaption", "form", "fieldset",
		"dl", "dt", "dd", "li", "table", "caption", "thead", "tfoot", "tbody", "colgroup", "col", "tr", "th",
		"td", "details", "menu", "plaintext", "template", "article", "main",
		"center",
		"dir", "applet", "marquee", "listing",
		"#root",
	}
	tagInlineTags = []string{
		"object", "base", "font", "tt", "i", "b", "u", "big", "small", "em", "strong", "dfn", "code", "samp", "kbd",
		"var", "cite", "abbr", "time", "acronym", "mark", "ruby", "rt", "rp", "rtc", "a", "img", "wbr", "map",
		"q",
		"sub", "sup", "bdo", "iframe", "embed", "span", "input", "select", "textarea", "label", "audio", "video", "canvas", "optgroup",
		"option", "legend", "datalist", "keygen", "output", "progress", "meter", "area", "param", "source", "track",
		"summary", "basefont", "bgsound", "data", "bdi", "s", "strike", "nobr",
		"ins", "del", "button", "picture", "slot",
		"rb",
	}
	tagInlineContainers = []string{
		"title", "p", "h1", "h2", "h3", "h4", "h5", "h6", "pre", "address", "li", "th", "td", "script", "style",
	}
	tagVoidTags = []string{
		"meta", "link", "base", "frame", "img", "br", "wbr", "embed", "hr", "input", "keygen", "col",
		"area", "basefont", "bgsound", "param", "source", "track",
	}
	tagPreserveWhitespaceTags = []string{
		"pre", "listing", "plaintext", "title", "textarea", "script",
	}
	tagRcDataTags = []string{"title", "textarea"}
	tagDataTags   = []string{"iframe", "noembed", "noframes", "script", "style", "xmp"}

	optScopeTags = []string{
		"applet", "caption", "html", "marquee", "object", "select", "table", "td", "template", "th",
	}
	optListScopeTags          = []string{"ol", "ul"}
	optButtonScopeTags        = []string{"button"}
	optTableScopeTags         = []string{"html", "table", "template"}
	optImpliedEndTags         = []string{"dd", "dt", "li", "optgroup", "option", "p", "rb", "rp", "rt", "rtc"}
	optThoroughImpliedEndTags = []string{
		"caption", "colgroup", "dd", "dt", "li", "optgroup", "option", "p", "rb", "rp", "rt", "rtc", "tbody", "td",
		"tfoot", "th", "thead", "tr",
	}
	optSpecialTags = []string{
		"address", "applet", "area", "article", "aside", "base", "basefont", "bgsound", "blockquote", "body", "br",
		"button", "caption", "center", "col", "colgroup", "dd", "details", "dir", "div", "dl", "dt", "embed",
		"fieldset", "figcaption", "figure", "footer", "form", "frame", "frameset", "h1", "h2", "h3", "h4", "h5",
		"h6", "head", "header", "hgroup", "hr", "html", "iframe", "img", "input", "keygen", "li", "link", "listing",
		"main", "marquee", "menu", "meta", "nav", "noembed", "noframes", "noscript", "object", "ol", "p", "param",
		"plaintext", "pre", "script", "search", "section", "select", "source", "style", "summary", "table", "tbody",
		"td", "template", "textarea", "tfoot", "th", "thead", "title", "tr", "track", "ul", "wbr", "xmp",
	}
)

var htmlTags map[string]*Tag

func parserOptionsFor(normalName, namespace string) int {
	opts := 0
	switch namespace {
	case nsHTML:
		if inList(normalName, optImpliedEndTags) {
			opts |= optImpliedEnd
		}
		if inList(normalName, optThoroughImpliedEndTags) {
			opts |= optThoroughImpliedEnd
		}
		if inList(normalName, optScopeTags) {
			opts |= optScope
		}
		if inList(normalName, optListScopeTags) {
			opts |= optListScope
		}
		if inList(normalName, optButtonScopeTags) {
			opts |= optButtonScope
		}
		if inList(normalName, optTableScopeTags) {
			opts |= optTableScope
		}
		if inList(normalName, optSpecialTags) {
			opts |= optSpecial
		}
	case nsMathML:
		if inList(normalName, []string{"annotation-xml", "mi", "mn", "mo", "ms", "mtext"}) {
			opts |= optScope | optSpecial
		}
	case nsSVG:
		if inList(normalName, []string{"desc", "foreignobject", "title"}) {
			opts |= optScope | optSpecial
		}
	}
	return opts
}

func initTags() {
	if htmlTags != nil {
		return
	}
	htmlTags = make(map[string]*Tag)
	addOpts := func(names []string, opt int) {
		for _, name := range names {
			t, ok := htmlTags[name]
			if !ok {
				t = &Tag{namespace: nsHTML, tagName: name, normalName: name}
				htmlTags[name] = t
			}
			t.options |= opt | tagKnown
		}
	}
	addOpts(tagBlockTags, tagBlock)
	addOpts(tagInlineTags, 0)
	addOpts(tagInlineContainers, tagInlineContainer)
	addOpts(tagVoidTags, tagVoid)
	addOpts(tagPreserveWhitespaceTags, tagPreserveWhitespace)
	addOpts(tagRcDataTags, tagRcData)
	addOpts(tagDataTags, tagData)
	for _, t := range htmlTags {
		t.parserOptions = parserOptionsFor(t.normalName, t.namespace)
	}
}

// tagFor mirrors TagSet.valueOf with HTML settings (tag case is lowered).
func tagFor(name, normalName, namespace string) *Tag {
	if normalName == "" {
		normalName = asciiLower(name)
	}
	if namespace == nsHTML {
		initTags()
		if t, ok := htmlTags[normalName]; ok {
			return t
		}
		t := &Tag{namespace: nsHTML, tagName: normalName, normalName: normalName}
		t.parserOptions = parserOptionsFor(normalName, nsHTML)
		htmlTags[normalName] = t
		return t
	}
	t := &Tag{namespace: namespace, tagName: name, normalName: normalName}
	t.options = namespaceTagOptions(name, namespace)
	t.parserOptions = parserOptionsFor(normalName, namespace)
	return t
}

// TagSet.initHtmlDefault registers options per namespace as well: MathML and SVG
// tags get Block/Data flags the HTML set does not give them. Lookup is by the
// case-preserved tag name, as TagSet.get(tagName, namespace) does.
func namespaceTagOptions(name, namespace string) int {
	switch namespace {
	case nsMathML:
		if name == "math" {
			return tagBlock
		}
	case nsSVG:
		if inList(name, []string{"svg", "femerge", "femergenode"}) {
			return tagBlock
		}
		if name == "script" {
			return tagData
		}
	}
	return 0
}
