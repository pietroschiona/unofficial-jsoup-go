// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import (
	"regexp"
	"strings"
)

// evaluator tests a node against a compiled CSS selector, mirroring
// org/jsoup/select/Evaluator.java. Legacy query mode is what the stdio driver gets
// (QueryMode.current() defaults to legacy), so the legacy branches are the ones
// implemented here.

type evaluator interface {
	matches(root, node, anchor *Node) bool
	wantsNodes() bool
	reset()
	cost() int
}

// baseEvaluator supplies the defaults most Evaluator subclasses inherit.
type baseEvaluator struct{}

func (baseEvaluator) wantsNodes() bool { return false }
func (baseEvaluator) reset()           {}
func (baseEvaluator) cost() int        { return 5 }

type evalAllElements struct{ baseEvaluator }

func (e *evalAllElements) matches(root, node, anchor *Node) bool { return isElementNode(node) }
func (e *evalAllElements) cost() int                             { return 10 }

type evalTag struct {
	baseEvaluator
	tagName string // ascii-lowercased
}

func newEvalTag(tagName string) *evalTag { return &evalTag{tagName: asciiLower(tagName)} }

func (e *evalTag) matches(root, node, anchor *Node) bool {
	return node != nil && node.kind == nkElement && node.nameIs(e.tagName)
}
func (e *evalTag) cost() int { return 1 }

type evalTagStartsWith struct {
	baseEvaluator
	tagName string
}

func (e *evalTagStartsWith) matches(root, node, anchor *Node) bool {
	return node != nil && node.kind == nkElement && strings.HasPrefix(node.normalName(), asciiLower(e.tagName))
}

type evalTagEndsWith struct {
	baseEvaluator
	tagName string
}

func (e *evalTagEndsWith) matches(root, node, anchor *Node) bool {
	return node != nil && node.kind == nkElement && strings.HasSuffix(node.normalName(), asciiLower(e.tagName))
}

type evalID struct {
	baseEvaluator
	id string
}

func (e *evalID) matches(root, node, anchor *Node) bool {
	return node != nil && node.kind == nkElement && node.id() == e.id
}
func (e *evalID) cost() int { return 2 }

type evalClass struct {
	baseEvaluator
	className string
}

func (e *evalClass) matches(root, node, anchor *Node) bool {
	return node != nil && node.kind == nkElement && node.hasClass(e.className)
}
func (e *evalClass) cost() int { return 8 }

// attribute presence
type evalAttribute struct {
	baseEvaluator
	key string // ascii-lowercased
}

func (e *evalAttribute) matches(root, node, anchor *Node) bool {
	return node != nil && node.hasAttrKey(e.key)
}
func (e *evalAttribute) cost() int { return 2 }

type evalAttributeStarting struct {
	baseEvaluator
	keyPrefix string
}

func (e *evalAttributeStarting) matches(root, node, anchor *Node) bool {
	if node == nil || node.attrs == nil {
		return false
	}
	for _, at := range node.attrs.list {
		if strings.HasPrefix(asciiLower(at.key), asciiLower(e.keyPrefix)) {
			return true
		}
	}
	return false
}
func (e *evalAttributeStarting) cost() int { return 6 }

// legacyAttribute returns the attribute value for a lower-cased key, or ok=false.
func legacyAttribute(node *Node, key string) (string, bool) {
	if node == nil {
		return "", false
	}
	key = asciiLower(key)
	if !node.hasAttrKey(key) {
		return "", false
	}
	return node.attrKey(key), true
}

type attributeOperator int

const (
	opEquals attributeOperator = iota
	opNotEquals
	opStartsWith
	opEndsWith
	opContains
	opContainsToken
	opDashMatch
)

// caseSensitivity is CssMatching.CaseSensitivity: Default lowercases both sides per
// the CSS path rules, Insensitive compares ASCII-case-insensitively, Sensitive is
// exact.
type caseSensitivity int

const (
	caseDefault caseSensitivity = iota
	caseInsensitive
	caseSensitive
)

// evalAttributeValue covers AttributeWithValue, AttributeWithValueNot, Starting,
// Ending, Containing, ContainingToken and DashPrefix. parsedCss selects the
// LegacyMatching.cssAttributeMatches rules (the path that accepts i/s flags and |=)
// instead of the legacy raw-value rules.
type evalAttributeValue struct {
	baseEvaluator
	key       string
	value     string
	operator  attributeOperator
	parsedCss bool
	flag      caseSensitivity
}

// newEvalAttributeKeyPair mirrors the legacy AttributeKeyPair(String, String)
// constructor: the value is lower-cased and a quoted value loses its quotes.
func newEvalAttributeKeyPair(key, value string, operator attributeOperator) *evalAttributeValue {
	if len(value) > 1 {
		first := value[0]
		if (first == '\'' || first == '"') && value[len(value)-1] == first {
			value = value[1 : len(value)-1]
		}
	}
	return &evalAttributeValue{key: key, value: lowerCase(value), operator: operator}
}

// newCssEvalAttributeValue is the parsed AttributeKeyPair(key, value, flag)
// constructor: operands are already decoded, so key and value stay as written.
func newCssEvalAttributeValue(key, value string, operator attributeOperator, flag caseSensitivity) *evalAttributeValue {
	return &evalAttributeValue{key: key, value: value, operator: operator, parsedCss: true, flag: flag}
}

func (e *evalAttributeValue) matches(root, node, anchor *Node) bool {
	if node == nil {
		return false
	}
	if e.parsedCss {
		actual, ok := legacyAttribute(node, e.key)
		if e.flag == caseDefault {
			if ok {
				actual = lowerCase(actual)
			}
			value := lowerCase(e.value)
			return cssMatchesAttributeValue(e.pointerOrNil(actual, ok), value, e.operator, false)
		}
		return cssMatchesAttributeValue(e.pointerOrNil(actual, ok), e.value, e.operator, e.flag == caseInsensitive)
	}
	if e.operator == opNotEquals {
		return !strings.EqualFold(e.value, node.attrKey(e.key))
	}
	actual, ok := legacyAttribute(node, e.key)
	if !ok {
		return false
	}
	switch e.operator {
	case opEquals:
		return strings.EqualFold(e.value, actual)
	case opStartsWith:
		return strings.HasPrefix(lowerCase(actual), e.value)
	case opEndsWith:
		return strings.HasSuffix(lowerCase(actual), e.value)
	case opContains:
		return strings.Contains(lowerCase(actual), e.value)
	case opDashMatch:
		actual = lowerCase(actual)
		return actual == e.value || strings.HasPrefix(actual, e.value+"-")
	}
	return false
}

// pointerOrNil models the nullable attribute lookup of the Java matcher.
func (e *evalAttributeValue) pointerOrNil(actual string, ok bool) *string {
	if !ok {
		return nil
	}
	return &actual
}

// cssMatchesAttributeValue is CssMatching.matchesAttributeValue.
func cssMatchesAttributeValue(actual *string, value string, operator attributeOperator, ignoreCase bool) bool {
	if operator == opNotEquals {
		return !cssMatchesAttributeValue(actual, value, opEquals, ignoreCase)
	}
	if actual == nil {
		return false
	}
	a := *actual
	if ignoreCase {
		a = asciiLower(a)
		value = asciiLower(value)
	}
	switch operator {
	case opEquals:
		return a == value
	case opStartsWith:
		return value != "" && strings.HasPrefix(a, value)
	case opEndsWith:
		return value != "" && strings.HasSuffix(a, value)
	case opContains:
		return value != "" && strings.Contains(a, value)
	case opDashMatch:
		return a == value || strings.HasPrefix(a, value+"-")
	case opContainsToken:
		return matchesAsciiToken(a, value)
	}
	return false
}

// matchesAsciiToken is CssMatching.matchesToken with TokenCase.Sensitive.
func matchesAsciiToken(tokens, value string) bool {
	if tokens == value {
		return true
	}
	if tokens == "" || len(tokens) < len(value) {
		return false
	}
	for i := 0; i < len(tokens); {
		for i < len(tokens) && isAsciiWhitespace(tokens[i]) {
			i++
		}
		start := i
		if start == len(tokens) {
			return false
		}
		for i < len(tokens) && !isAsciiWhitespace(tokens[i]) {
			i++
		}
		if i-start == len(value) && tokens[start:i] == value {
			return true
		}
	}
	return false
}

// evalAttributeMatching is AttributeWithValueMatching: a regex find over the value.
type evalAttributeMatching struct {
	baseEvaluator
	key     string
	pattern *regexp.Regexp
}

func (e *evalAttributeMatching) matches(root, node, anchor *Node) bool {
	actual, ok := legacyAttribute(node, e.key)
	return ok && e.pattern.MatchString(actual)
}
func (e *evalAttributeMatching) cost() int { return 8 }

// index evaluators
type evalIndexLessThan struct {
	baseEvaluator
	index int
}

func (e *evalIndexLessThan) matches(root, node, anchor *Node) bool {
	return node != nil && node != root && node.elementSiblingIndex() < e.index
}

type evalIndexGreaterThan struct {
	baseEvaluator
	index int
}

func (e *evalIndexGreaterThan) matches(root, node, anchor *Node) bool {
	return node != nil && node.elementSiblingIndex() > e.index
}

type evalIndexEquals struct {
	baseEvaluator
	index int
}

func (e *evalIndexEquals) matches(root, node, anchor *Node) bool {
	return node != nil && node.elementSiblingIndex() == e.index
}

type evalFirstChild struct{ baseEvaluator }

func (e *evalFirstChild) matches(root, node, anchor *Node) bool {
	if node == nil {
		return false
	}
	p := node.parent
	return p != nil && p.kind != nkDocument && node == p.firstElementChild()
}

type evalLastChild struct{ baseEvaluator }

func (e *evalLastChild) matches(root, node, anchor *Node) bool {
	if node == nil {
		return false
	}
	p := node.parent
	return p != nil && p.kind != nkDocument && node == p.lastElementChild()
}

// cssNthEvaluator implements CssNthEvaluator. position is supplied by the concrete
// nth variant (Go embedding does not dispatch to the outer type's method).
type cssNthEvaluator struct {
	baseEvaluator
	a        int // step
	b        int // offset
	position func(element *Node) int
}

func (e *cssNthEvaluator) matches(root, node, anchor *Node) bool {
	if node == nil {
		return false
	}
	p := node.parent
	if p == nil || p.kind == nkDocument {
		return false
	}
	pos := e.position(node)
	if e.a == 0 {
		return pos == e.b
	}
	return (pos-e.b)*e.a >= 0 && (pos-e.b)%e.a == 0
}

type evalNthChild struct{ *cssNthEvaluator }

func newEvalNthChild(a, b int) *evalNthChild {
	return &evalNthChild{&cssNthEvaluator{a: a, b: b, position: func(element *Node) int {
		return element.elementSiblingIndex() + 1
	}}}
}

type evalNthLastChild struct{ *cssNthEvaluator }

func newEvalNthLastChild(a, b int) *evalNthLastChild {
	return &evalNthLastChild{&cssNthEvaluator{a: a, b: b, position: func(element *Node) int {
		if element.parent == nil {
			return 0
		}
		return element.parent.elementChildrenSize() - element.elementSiblingIndex()
	}}}
}

type evalNthOfType struct{ *cssNthEvaluator }

func newEvalNthOfType(a, b int) *evalNthOfType {
	return &evalNthOfType{&cssNthEvaluator{a: a, b: b, position: func(element *Node) int {
		if element.parent == nil {
			return 0
		}
		pos := 0
		for _, child := range element.parent.children {
			if child.kind == nkElement && child.normalName() == element.normalName() {
				pos++
			}
			if child == element {
				break
			}
		}
		return pos
	}}}
}

type evalNthLastOfType struct{ *cssNthEvaluator }

func newEvalNthLastOfType(a, b int) *evalNthLastOfType {
	return &evalNthLastOfType{&cssNthEvaluator{a: a, b: b, position: func(element *Node) int {
		pos := 0
		for i := len(element.parent.children) - 1; i >= 0; i-- {
			child := element.parent.children[i]
			if child.kind == nkElement && child.normalName() == element.normalName() {
				pos++
			}
			if child == element {
				break
			}
		}
		return pos
	}}}
}

func sameType(first, second *Node) bool {
	if first == nil || first.kind != nkElement {
		return false
	}
	return first.normalName() == second.normalName()
}

// content evaluators
type evalContainsText struct {
	baseEvaluator
	searchText string
}

func newEvalContainsText(searchText string) *evalContainsText {
	return &evalContainsText{searchText: lowerCase(normaliseWhitespace(searchText))}
}

func (e *evalContainsText) matches(root, node, anchor *Node) bool {
	return node != nil && strings.Contains(lowerCase(elementText(node)), e.searchText)
}
func (e *evalContainsText) cost() int { return 10 }

type evalContainsOwnText struct {
	baseEvaluator
	searchText string
}

func newEvalContainsOwnText(searchText string) *evalContainsOwnText {
	return &evalContainsOwnText{searchText: lowerCase(normaliseWhitespace(searchText))}
}

func (e *evalContainsOwnText) matches(root, node, anchor *Node) bool {
	return node != nil && strings.Contains(lowerCase(ownText(node)), e.searchText)
}
func (e *evalContainsOwnText) cost() int { return 10 }

type evalMatches struct {
	baseEvaluator
	pattern *regexp.Regexp
	own     bool
}

func (e *evalMatches) matches(root, node, anchor *Node) bool {
	if node == nil {
		return false
	}
	if e.own {
		return e.pattern.MatchString(ownText(node))
	}
	return e.pattern.MatchString(elementText(node))
}
func (e *evalMatches) cost() int { return 7 }

// wholeOwnText is Element.wholeOwnText: non-normalized direct text children, <br> as
// a newline, no descendant text.
func wholeOwnText(n *Node) string {
	var sb strings.Builder
	for _, c := range n.children {
		if c.kind == nkText {
			sb.WriteString(c.value)
		} else if c.kind == nkElement && c.nameIs("br") {
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}

func nodeRoot(n *Node) *Node {
	for n != nil && n.parent != nil {
		n = n.parent
	}
	return n
}

// documentElementOrSelf returns the document element for a Document, else the node.
func documentElementOrSelf(n *Node) *Node {
	if n == nil {
		return nil
	}
	if n.kind == nkDocument {
		if el := n.firstElementChild(); el != nil {
			return el
		}
	}
	return n
}

// evalRoot is Evaluator.IsRoot: the document element of the query's document.
type evalRoot struct{ baseEvaluator }

func (e *evalRoot) matches(root, node, anchor *Node) bool {
	if node == nil {
		return false
	}
	return node == documentElementOrSelf(nodeRoot(root))
}
func (e *evalRoot) cost() int { return 1 }

// evalScope is Evaluator.IsScope: the query scope (document element or self).
type evalScope struct{ baseEvaluator }

func (e *evalScope) matches(root, node, anchor *Node) bool {
	if node == nil {
		return false
	}
	return node == documentElementOrSelf(root)
}
func (e *evalScope) cost() int { return 1 }

type evalOnlyChild struct{ baseEvaluator }

func (e *evalOnlyChild) matches(root, node, anchor *Node) bool {
	if node == nil || node.parent == nil || node.parent.kind == nkDocument {
		return false
	}
	count := 0
	for _, c := range node.parent.children {
		if c.kind == nkElement {
			count++
		}
	}
	return count == 1
}

type evalOnlyOfType struct{ baseEvaluator }

func (e *evalOnlyOfType) matches(root, node, anchor *Node) bool {
	if node == nil || node.parent == nil || node.parent.kind == nkDocument {
		return false
	}
	pos := 0
	for _, c := range node.parent.children {
		if c.kind == nkElement && c.normalName() == node.normalName() {
			pos++
			if pos > 1 {
				break
			}
		}
	}
	return pos == 1
}

type evalEmpty struct{ baseEvaluator }

func (e *evalEmpty) matches(root, node, anchor *Node) bool {
	if node == nil {
		return false
	}
	for _, c := range node.children {
		switch c.kind {
		case nkText:
			if !isBlankString(c.value) {
				return false
			}
		case nkData, nkCData:
			return false
		case nkComment, nkPI, nkDoctype:
			// allowed, does not make the element non-empty
		default:
			return false
		}
	}
	return true
}

func isBlankString(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isAsciiWhitespace(s[i]) {
			return false
		}
	}
	return true
}

type evalContainsWholeText struct {
	baseEvaluator
	searchText string
}

func (e *evalContainsWholeText) matches(root, node, anchor *Node) bool {
	return node != nil && strings.Contains(wholeText(node), e.searchText)
}
func (e *evalContainsWholeText) cost() int { return 10 }

type evalContainsWholeOwnText struct {
	baseEvaluator
	searchText string
}

func (e *evalContainsWholeOwnText) matches(root, node, anchor *Node) bool {
	return node != nil && strings.Contains(wholeOwnText(node), e.searchText)
}

type evalContainsData struct {
	baseEvaluator
	searchText string
}

func newEvalContainsData(searchText string) *evalContainsData {
	return &evalContainsData{searchText: lowerCase(searchText)}
}

func (e *evalContainsData) matches(root, node, anchor *Node) bool {
	if node == nil {
		return false
	}
	return strings.Contains(lowerCase(nodeData(node)), e.searchText) // not whitespace normalized
}
func (e *evalContainsData) cost() int { return 10 }

// nodeData is Element.data(): the combined data nodes under an element.
func nodeData(n *Node) string {
	var sb strings.Builder
	var walk func(*Node)
	walk = func(cur *Node) {
		switch cur.kind {
		case nkData, nkCData, nkComment:
			sb.WriteString(cur.value)
		case nkElement, nkDocument:
			for _, c := range cur.children {
				walk(c)
			}
		}
	}
	walk(n)
	return sb.String()
}

type evalMatchesWholeText struct {
	baseEvaluator
	pattern *regexp.Regexp
}

func (e *evalMatchesWholeText) matches(root, node, anchor *Node) bool {
	return node != nil && e.pattern.MatchString(wholeText(node))
}
func (e *evalMatchesWholeText) cost() int { return 8 }

type evalMatchesWholeOwnText struct {
	baseEvaluator
	pattern *regexp.Regexp
}

func (e *evalMatchesWholeOwnText) matches(root, node, anchor *Node) bool {
	return node != nil && e.pattern.MatchString(wholeOwnText(node))
}

// node-context evaluators (NodeEvaluator): they test the node itself, not element text.

type nodeInstanceType struct {
	baseEvaluator
	kind     int // -1 = any Node, -2 = any leaf node, else a NodeKind
	target   string
	selector string
}

func (e *nodeInstanceType) wantsNodes() bool { return true }
func (e *nodeInstanceType) cost() int        { return 1 }

func (e *nodeInstanceType) matches(root, node, anchor *Node) bool {
	if node == nil {
		return false
	}
	switch e.kind {
	case -1:
		return true
	case -2:
		return node.kind != nkElement && node.kind != nkDocument
	}
	if e.kind == int(nkText) {
		// CDataNode extends TextNode in jsoup, so ::text covers both
		return node.kind == nkText || node.kind == nkCData
	}
	if int(node.kind) != e.kind {
		return false
	}
	if e.target != "" {
		return node.kind == nkPI && node.target == e.target
	}
	return true
}

// evalNodeContainsValue is NodeEvaluator.ContainsValue.
type evalNodeContainsValue struct {
	baseEvaluator
	searchText string
}

func newEvalNodeContainsValue(searchText string) *evalNodeContainsValue {
	return &evalNodeContainsValue{searchText: lowerCase(normaliseWhitespace(searchText))}
}

func (e *evalNodeContainsValue) wantsNodes() bool { return true }
func (e *evalNodeContainsValue) cost() int        { return 6 }

func (e *evalNodeContainsValue) matches(root, node, anchor *Node) bool {
	return node != nil && strings.Contains(lowerCase(nodeValue(node)), e.searchText)
}

// evalNodeMatchesValue is NodeEvaluator.MatchesValue.
type evalNodeMatchesValue struct {
	baseEvaluator
	pattern *regexp.Regexp
}

func (e *evalNodeMatchesValue) wantsNodes() bool { return true }
func (e *evalNodeMatchesValue) cost() int        { return 8 }

func (e *evalNodeMatchesValue) matches(root, node, anchor *Node) bool {
	return node != nil && e.pattern.MatchString(nodeValue(node))
}

// nodeBlank is NodeEvaluator.BlankValue: no value or whitespace only.
type nodeBlank struct{ baseEvaluator }

func (e *nodeBlank) wantsNodes() bool { return true }
func (e *nodeBlank) cost() int        { return 4 }
func (e *nodeBlank) matches(root, node, anchor *Node) bool {
	return node != nil && isBlankString(nodeValue(node))
}

// nodeValue is Node.nodeValue(): Element whole own text, leaf node value.
func nodeValue(n *Node) string {
	switch n.kind {
	case nkElement:
		return wholeOwnText(n)
	case nkDocument, nkDoctype:
		return ""
	}
	return n.value
}
