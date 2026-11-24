// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Ports of QueryParser.java and LegacyQueryParser.java. The driver runs in legacy
// query mode (QueryMode.current() defaults to legacy), which is the mode implemented
// here.

type selectorParseException struct{ msg string }

func (e *selectorParseException) Error() string { return e.msg }

func parseError(format string, args ...interface{}) error {
	return &selectorParseException{msg: fmt.Sprintf(format, args...)}
}

const maxQueryComplexity = 128

// cssQueue is the subset of org/jsoup/parser/TokenQueue used by the selector parser.
type cssQueue struct {
	s   string
	pos int
}

func (q *cssQueue) isEmpty() bool { return q.pos >= len(q.s) }

func (q *cssQueue) current() byte {
	if q.pos < len(q.s) {
		return q.s[q.pos]
	}
	return 0
}

func (q *cssQueue) consume() byte {
	c := q.current()
	if q.pos < len(q.s) {
		q.pos++
	}
	return c
}

func (q *cssQueue) advance() {
	if q.pos < len(q.s) {
		q.pos++
	}
}

func (q *cssQueue) matches(seq string) bool {
	return strings.HasPrefix(strings.ToLower(q.remainder()), strings.ToLower(seq))
}

func (q *cssQueue) matchesChar(c byte) bool { return !q.isEmpty() && q.s[q.pos] == c }

func (q *cssQueue) matchesAny(chars string) bool {
	return !q.isEmpty() && strings.IndexByte(chars, q.s[q.pos]) >= 0
}

func (q *cssQueue) matchChomp(seq string) bool {
	if q.matches(seq) {
		q.pos += len(seq)
		return true
	}
	return false
}

func (q *cssQueue) matchChompChar(c byte) bool {
	if q.matchesChar(c) {
		q.pos++
		return true
	}
	return false
}

func (q *cssQueue) consumeWhitespace() bool {
	start := q.pos
	for !q.isEmpty() && isAsciiWhitespace(q.s[q.pos]) {
		q.pos++
	}
	return q.pos > start
}

func (q *cssQueue) matchesWhitespace() bool { return !q.isEmpty() && isAsciiWhitespace(q.s[q.pos]) }

func (q *cssQueue) matchesWord() bool {
	if q.isEmpty() {
		return false
	}
	c := q.s[q.pos]
	return isAsciiLetter(rune(c)) || (c >= '0' && c <= '9')
}

func (q *cssQueue) remainder() string {
	if q.isEmpty() {
		return ""
	}
	return q.s[q.pos:]
}

func isIdentByte(c byte) bool {
	return c == '-' || c == '_' || (c >= '0' && c <= '9') || isAsciiLetter(rune(c)) || c >= 0x80
}

// consumeToAny pulls the string up to the first occurrence of any sequence, leaving
// the sequence on the queue.
func (q *cssQueue) consumeToAny(seqs []string) string {
	start := q.pos
outer:
	for !q.isEmpty() {
		for _, seq := range seqs {
			if q.matches(seq) {
				break outer
			}
		}
		q.pos++
	}
	return q.s[start:q.pos]
}

// consumeCssIdentifier decodes a CSS identifier, including backslash escapes.
func (q *cssQueue) consumeCssIdentifier() string {
	var sb strings.Builder
	for !q.isEmpty() {
		c := q.s[q.pos]
		if c == '\\' {
			q.pos++
			sb.WriteString(q.consumeEscape())
			continue
		}
		if !isIdentByte(c) {
			break
		}
		sb.WriteByte(c)
		q.pos++
	}
	return sb.String()
}

func (q *cssQueue) consumeElementSelector() string {
	var sb strings.Builder
	for !q.isEmpty() {
		c := q.s[q.pos]
		if c == '\\' {
			q.pos++
			sb.WriteString(q.consumeEscape())
			continue
		}
		if !isIdentByte(c) && c != '*' && c != '|' {
			break
		}
		sb.WriteByte(c)
		q.pos++
	}
	return sb.String()
}

func (q *cssQueue) consumeEscape() string {
	if q.isEmpty() {
		return ""
	}
	c := q.s[q.pos]
	if isHexDigit(rune(c)) {
		start := q.pos
		for q.pos < len(q.s) && q.pos-start < 6 && isHexDigit(rune(q.s[q.pos])) {
			q.pos++
		}
		value, err := strconv.ParseInt(q.s[start:q.pos], 16, 32)
		if err != nil || value == 0 {
			return "�"
		}
		if !q.isEmpty() && isAsciiWhitespace(q.s[q.pos]) {
			q.pos++
		}
		return string(rune(value))
	}
	q.pos++
	return string(c)
}

// chompBalanced mirrors TokenQueue.chompBalanced: the delimiters are in the queue, and
// consumption stops as soon as the nesting depth returns to zero.
func (q *cssQueue) chompBalanced(open, close byte) (string, error) {
	return q.chompBalancedAt(open, close, 0)
}

// chompBalancedRemainder mirrors TokenQueue.chompBalancedRemainder: the opening
// delimiter was already consumed, so the scan starts one level deep.
func (q *cssQueue) chompBalancedRemainder(open, close byte) (string, error) {
	return q.chompBalancedAt(open, close, 1)
}

func (q *cssQueue) chompBalancedAt(open, close byte, depth int) (string, error) {
	startPos := q.pos
	var sb strings.Builder
	inSingle, inDouble, inRegexQE := false, false, false
	prev := byte(0)
	for {
		if q.isEmpty() {
			break
		}
		c := q.consume()
		if prev == '\\' {
			if c == 'Q' {
				inRegexQE = true
			} else if c == 'E' {
				inRegexQE = false
			}
			sb.WriteByte(c)
		} else {
			if c == '\'' && c != open && !inDouble {
				inSingle = !inSingle
			} else if c == '"' && c != open && !inSingle {
				inDouble = !inDouble
			}
			if inSingle || inDouble || inRegexQE {
				sb.WriteByte(c)
			} else if c == open {
				depth++
				if depth > 1 {
					sb.WriteByte(c)
				}
			} else if c == close {
				depth--
				if depth > 0 {
					sb.WriteByte(c)
				}
			} else {
				sb.WriteByte(c)
			}
		}
		prev = c
		if depth <= 0 {
			break
		}
	}
	if depth > 0 {
		q.pos = startPos
		return "", parseError("Did not find balanced marker at '%s'", sb.String())
	}
	return sb.String(), nil
}

func (q *cssQueue) consumeCssValue() (string, error) {
	if q.matchesChar('\'') || q.matchesChar('"') {
		return q.consumeCssString()
	}
	first := q.current()
	if !(first == '\\' || first == '-' || first == '_' || isAsciiLetter(rune(first)) || first >= 0x80) {
		return "", parseError("Attribute value must be a CSS identifier or quoted string")
	}
	value := q.consumeCssIdentifier()
	if value == "" {
		return "", parseError("Attribute value expected")
	}
	return value, nil
}

func (q *cssQueue) consumeCssString() (string, error) {
	quote := q.consume()
	var sb strings.Builder
	for !q.isEmpty() {
		c := q.consume()
		if c == quote {
			return sb.String(), nil
		}
		if c == '\\' {
			sb.WriteString(q.consumeEscape())
			continue
		}
		sb.WriteByte(c)
	}
	return "", parseError("Did not find balanced marker at '%s'", sb.String())
}

func trimAsciiWhitespace(s string) string {
	return strings.Trim(s, " \t\n\r\f")
}

// queryParser is QueryParser.
type queryParser struct {
	q             *cssQueue
	query         string
	complexity    int
	inNodeContext bool // ::comment:contains acts on the node value, not the element text
}

// parseQuery is QueryParser.parse(String): legacy query mode.
func parseQuery(query string) (evaluator, error) {
	trimmed := trimAsciiWhitespace(query)
	if trimmed == "" {
		return nil, parseError("query must not be empty")
	}
	p := &queryParser{q: &cssQueue{s: trimmed}, query: trimmed}
	return p.parse()
}

func (p *queryParser) parse() (evaluator, error) {
	group, err := p.parseSelectorGroup()
	if err != nil {
		return nil, err
	}
	eval := group.evaluator()
	p.q.consumeWhitespace()
	if !p.q.isEmpty() {
		return nil, parseError("Could not parse query '%s': unexpected token at '%s'", p.query, p.q.remainder())
	}
	return eval, nil
}

type selectorGroup struct {
	selectors []*complexSelector
}

func (g *selectorGroup) evaluator() evaluator {
	first := g.selectors[0].evaluator()
	if len(g.selectors) == 1 {
		return first
	}
	var evs []evaluator
	if or, ok := first.(*orEvaluator); ok {
		evs = append(evs, or.evaluators...)
	} else {
		evs = append(evs, first)
	}
	for i := 1; i < len(g.selectors); i++ {
		evs = append(evs, g.selectors[i].evaluator())
	}
	return newOr(evs)
}

type complexSelector struct {
	compounds         []evaluator
	combinators       []byte
	leadingCombinator byte
}

func (s *complexSelector) evaluator() evaluator {
	var anchor evaluator
	if s.leadingCombinator != 0 {
		anchor = &queryRoot{}
	}
	return s.build(anchor)
}

func (s *complexSelector) relativeEvaluator() evaluator {
	if len(s.compounds) == 1 && (s.leadingCombinator != '+' || !s.wantsNodes()) {
		return s.compounds[0]
	}
	var anchor evaluator
	if s.leadingCombinator != 0 {
		anchor = &relativeAnchor{}
	}
	return s.build(anchor)
}

func (s *complexSelector) build(anchor evaluator) evaluator {
	left := s.compounds[0]
	if anchor != nil {
		if s.leadingCombinator == 0 {
			left = combinator(anchor, ' ', left)
		} else {
			left = combinator(anchor, s.leadingCombinator, left)
		}
	}
	for i := range s.combinators {
		left = combinator(left, s.combinators[i], s.compounds[i+1])
	}
	return left
}

func (s *complexSelector) wantsNodes() bool {
	for _, c := range s.compounds {
		if c.wantsNodes() {
			return true
		}
	}
	return false
}

func (p *queryParser) parseSelectorGroup() (*selectorGroup, error) {
	var selectors []*complexSelector
	for {
		sel, err := p.parseSelector()
		if err != nil {
			return nil, err
		}
		selectors = append(selectors, sel)
		if !p.q.matchChompChar(',') {
			break
		}
	}
	return &selectorGroup{selectors: selectors}, nil
}

func (p *queryParser) parseSelector() (*complexSelector, error) {
	p.q.consumeWhitespace()
	var leading byte
	if p.q.matchesAny(">+~") {
		leading = p.q.consume()
	}
	if leading != 0 {
		if err := p.consumeStructuralStep(); err != nil {
			return nil, err
		}
	}
	first, err := p.parseSimpleSequence()
	if err != nil {
		return nil, err
	}
	compounds := []evaluator{first}
	var combinators []byte
	for {
		var combinator byte
		if p.q.consumeWhitespace() {
			combinator = ' '
		}
		if p.q.matchesAny(">+~") {
			combinator = p.q.consume()
		} else if p.q.matchesAny(",)") || p.q.isEmpty() {
			break
		}
		if combinator == 0 {
			break
		}
		if err := p.consumeStructuralStep(); err != nil {
			return nil, err
		}
		next, err := p.parseSimpleSequence()
		if err != nil {
			return nil, err
		}
		combinators = append(combinators, combinator)
		compounds = append(compounds, next)
	}
	return &complexSelector{compounds: compounds, combinators: combinators, leadingCombinator: leading}, nil
}

func (p *queryParser) parseSimpleSequence() (evaluator, error) {
	p.q.consumeWhitespace()
	var first evaluator
	if p.q.matchesWord() || p.q.matches("*|") {
		var err error
		first, err = p.byTag()
		if err != nil {
			return nil, err
		}
	} else if p.q.matchChompChar('*') {
		first = &evalAllElements{}
	}
	if first == nil {
		var err error
		first, err = p.parseSubclass()
		if err != nil {
			return nil, err
		}
	}
	if first == nil {
		return nil, parseError("Could not parse query '%s': unexpected token at '%s'", p.query, p.q.remainder())
	}
	return p.parseRemainingSubclasses(first)
}

func (p *queryParser) parseRemainingSubclasses(first evaluator) (evaluator, error) {
	next, err := p.parseSubclass()
	if err != nil {
		return nil, err
	}
	if next == nil {
		return first, nil
	}
	evs := []evaluator{first}
	for next != nil {
		evs = append(evs, next)
		next, err = p.parseSubclass()
		if err != nil {
			return nil, err
		}
	}
	return newAnd(evs), nil
}

func combinator(left evaluator, relation byte, right evaluator) evaluator {
	switch relation {
	case '>':
		if run, ok := left.(*immediateParentRun); ok {
			run.add(right)
			return run
		}
		run := newImmediateParentRun(left)
		run.add(right)
		return run
	case ' ':
		return newAnd([]evaluator{&ancestorEvaluator{structuralEvaluator{inner: left}}, right})
	case '+':
		return newAnd([]evaluator{&immediatePreviousSiblingEvaluator{structuralEvaluator{inner: left}}, right})
	case '~':
		return newAnd([]evaluator{&previousSiblingEvaluator{structuralEvaluator{inner: left}}, right})
	}
	return nil
}

func (p *queryParser) parseSubclass() (evaluator, error) {
	if p.q.matchChompChar('#') {
		return p.byID()
	}
	if p.q.matchChompChar('.') {
		return p.byClass()
	}
	if p.q.matchesChar('[') {
		return p.byAttribute()
	}
	if p.q.matchChomp("::") {
		return p.parseNodeSelector()
	}
	if p.q.matchChompChar(':') {
		return p.parsePseudoSelector()
	}
	return nil, nil
}

// parseNodeSelector parses ::node, ::leafnode, ::text, ::comment, ::data, ::cdata and
// ::pi[(target)], then any subclasses in node-value context.
func (p *queryParser) parseNodeSelector() (evaluator, error) {
	if err := p.consumeStructuralStep(); err != nil {
		return nil, err
	}
	pseudo := p.q.consumeCssIdentifier()
	var nodeType evaluator
	switch pseudo {
	case "node":
		nodeType = &nodeInstanceType{kind: -1, selector: "::" + pseudo}
	case "leafnode":
		nodeType = &nodeInstanceType{kind: -2, selector: "::" + pseudo}
	case "text":
		nodeType = &nodeInstanceType{kind: int(nkText), selector: "::" + pseudo}
	case "comment":
		nodeType = &nodeInstanceType{kind: int(nkComment), selector: "::" + pseudo}
	case "data":
		nodeType = &nodeInstanceType{kind: int(nkData), selector: "::" + pseudo}
	case "cdata":
		nodeType = &nodeInstanceType{kind: int(nkCData), selector: "::" + pseudo}
	case "pi":
		pi, err := p.piSelector()
		if err != nil {
			return nil, err
		}
		nodeType = pi
	default:
		return nil, parseError("Could not parse query '%s': unknown node type '::%s'", p.query, pseudo)
	}
	previous := p.inNodeContext
	p.inNodeContext = true
	defer func() { p.inNodeContext = previous }()
	return p.parseRemainingSubclasses(nodeType)
}

// piSelector parses an optional processing-instruction target.
func (p *queryParser) piSelector() (evaluator, error) {
	if !p.q.matchesChar('(') {
		return &nodeInstanceType{kind: int(nkPI), selector: "::pi"}, nil
	}
	argument, err := p.consumeParens()
	if err != nil {
		return nil, err
	}
	argument = trimAsciiWhitespace(argument)
	if argument == "" {
		return nil, parseError("::pi target must not be empty")
	}
	target := (&cssQueue{s: argument}).consumeCssIdentifier()
	if trimAsciiWhitespace(argument[len(target):]) != "" {
		return nil, parseError("::pi target must be a CSS identifier")
	}
	return &nodeInstanceType{kind: int(nkPI), target: target, selector: "::pi(" + target + ")"}, nil
}

func (p *queryParser) parsePseudoSelector() (evaluator, error) {
	pseudo := p.q.consumeCssIdentifier()
	switch pseudo {
	case "lt":
		index, err := p.consumeIndex()
		if err != nil {
			return nil, err
		}
		return &evalIndexLessThan{index: index}, nil
	case "gt":
		index, err := p.consumeIndex()
		if err != nil {
			return nil, err
		}
		return &evalIndexGreaterThan{index: index}, nil
	case "eq":
		index, err := p.consumeIndex()
		if err != nil {
			return nil, err
		}
		return &evalIndexEquals{index: index}, nil
	case "has":
		return p.has()
	case "is":
		return p.parseNested(nestedIs, ":is() must have a selector")
	case "contains":
		return p.contains(false)
	case "containsOwn":
		return p.contains(true)
	case "containsWholeText":
		return p.containsWholeText(false)
	case "containsWholeOwnText":
		return p.containsWholeText(true)
	case "containsData":
		return p.containsData()
	case "matches":
		return p.matches(false)
	case "matchesAttr":
		return p.matchesAttr()
	case "matchesOwn":
		return p.matches(true)
	case "matchesWholeText":
		return p.matchesWholeText(false)
	case "matchesWholeOwnText":
		return p.matchesWholeText(true)
	case "not":
		return p.parseNested(nestedNot, ":not(selector) subselect must not be empty")
	case "nth-child":
		return p.cssNthChild(false, false)
	case "nth-last-child":
		return p.cssNthChild(true, false)
	case "nth-of-type":
		return p.cssNthChild(false, true)
	case "nth-last-of-type":
		return p.cssNthChild(true, true)
	case "first-child":
		return &evalFirstChild{}, nil
	case "last-child":
		return &evalLastChild{}, nil
	case "first-of-type":
		return newEvalNthOfType(0, 1), nil
	case "last-of-type":
		return newEvalNthLastOfType(0, 1), nil
	case "only-child":
		return &evalOnlyChild{}, nil
	case "only-of-type":
		return &evalOnlyOfType{}, nil
	case "empty":
		return &evalEmpty{}, nil
	case "blank":
		return &nodeBlank{}, nil
	case "scope":
		return &evalScope{}, nil
	case "root":
		return &evalRoot{}, nil
	case "matchText":
		return nil, parseError(":matchText is no longer supported. Use Element#selectNodes(String, Class) with selector ::text and class TextNode instead.")
	}
	return nil, parseError("Could not parse query '%s': unexpected token at '%s'", p.query, p.q.remainder())
}

func (p *queryParser) byID() (evaluator, error) {
	id := p.q.consumeCssIdentifier()
	if id == "" {
		return nil, parseError("ID must not be empty")
	}
	return &evalID{id: id}, nil
}

func (p *queryParser) byClass() (evaluator, error) {
	className := p.q.consumeCssIdentifier()
	if className == "" {
		return nil, parseError("Class must not be empty")
	}
	return &evalClass{className: strings.TrimSpace(className)}, nil
}

func (p *queryParser) byTag() (evaluator, error) {
	tagName := p.q.consumeElementSelector()
	if tagName == "" {
		return nil, parseError("Tag name must not be empty")
	}
	if strings.HasPrefix(tagName, "*|") {
		plain := tagName[2:]
		return newOr([]evaluator{newEvalTag(plain), &evalTagEndsWith{tagName: ":" + plain}}), nil
	}
	if strings.HasSuffix(tagName, "|*") {
		ns := tagName[:len(tagName)-2] + ":"
		return &evalTagStartsWith{tagName: ns}, nil
	}
	if strings.Contains(tagName, "|") {
		tagName = strings.ReplaceAll(tagName, "|", ":")
	}
	return newEvalTag(tagName), nil
}

func (p *queryParser) byAttribute() (evaluator, error) {
	return parseLegacyAttribute(p.q, p.query)
}

func (p *queryParser) consumeParens() (string, error) {
	if !p.q.matchesChar('(') {
		return "", parseError("Expected '(' in query '%s'", p.query)
	}
	return p.q.chompBalanced('(', ')')
}

func (p *queryParser) consumeIndex() (int, error) {
	index, err := p.consumeParens()
	if err != nil {
		return 0, err
	}
	index = strings.TrimSpace(index)
	if !isNumericString(index) {
		return 0, parseError("Index must be numeric")
	}
	n, err := strconv.Atoi(index)
	if err != nil {
		return 0, parseError("%s", err.Error())
	}
	return n, nil
}

// javaParseInt mirrors Integer.parseInt error text on failure.
func javaParseInt(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, parseError("For input string: \"%s\"", s)
	}
	return n, nil
}

// isNumericString is StringUtil.isNumeric: digits only.
func isNumericString(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (p *queryParser) contains(own bool) (evaluator, error) {
	text, err := p.consumeParens()
	if err != nil {
		return nil, err
	}
	text = unescapeCSS(text)
	if text == "" {
		name := ":contains"
		if own {
			name = ":containsOwn"
		}
		return nil, parseError("%s(text) query must not be empty", name)
	}
	if p.inNodeContext {
		return newEvalNodeContainsValue(text), nil
	}
	if own {
		return newEvalContainsOwnText(text), nil
	}
	return newEvalContainsText(text), nil
}

func (p *queryParser) containsWholeText(own bool) (evaluator, error) {
	text, err := p.consumeParens()
	if err != nil {
		return nil, err
	}
	text = unescapeCSS(text)
	if text == "" {
		name := ":containsWholeText"
		if own {
			name = ":containsWholeOwnText"
		}
		return nil, parseError("%s(text) query must not be empty", name)
	}
	if own {
		return &evalContainsWholeOwnText{searchText: text}, nil
	}
	return &evalContainsWholeText{searchText: text}, nil
}

func (p *queryParser) containsData() (evaluator, error) {
	text, err := p.consumeParens()
	if err != nil {
		return nil, err
	}
	text = unescapeCSS(text)
	if text == "" {
		return nil, parseError(":containsData(text) query must not be empty")
	}
	return newEvalContainsData(text), nil
}

// unescapeCSS is TokenQueue.unescape for the selector text arguments.
func unescapeCSS(in string) string {
	if !strings.Contains(in, "\\") {
		return in
	}
	var sb strings.Builder
	var last byte
	for i := 0; i < len(in); i++ {
		c := in[i]
		if c == '\\' {
			if last == '\\' {
				sb.WriteByte(c)
				c = 0
			}
		}
		if c != 0 {
			sb.WriteByte(c)
		}
		last = c
	}
	return sb.String()
}

func (p *queryParser) matches(own bool) (evaluator, error) {
	patternText, err := p.consumeRegex(":matches")
	if err != nil {
		return nil, err
	}
	re, err := regexp.Compile(patternText)
	if err != nil {
		return nil, parseError("%s", err.Error())
	}
	if p.inNodeContext {
		return &evalNodeMatchesValue{pattern: re}, nil
	}
	return &evalMatches{pattern: re, own: own}, nil
}

func (p *queryParser) matchesWholeText(own bool) (evaluator, error) {
	name := ":matchesWholeText"
	if own {
		name = ":matchesWholeOwnText"
	}
	patternText, err := p.consumeRegex(name)
	if err != nil {
		return nil, err
	}
	re, err := regexp.Compile(patternText)
	if err != nil {
		return nil, parseError("%s", err.Error())
	}
	if own {
		return &evalMatchesWholeOwnText{pattern: re}, nil
	}
	return &evalMatchesWholeText{pattern: re}, nil
}

// matchesAttr parses :matchesAttr(key, regex), leaving regex escapes intact.
func (p *queryParser) matchesAttr() (evaluator, error) {
	if !p.q.matchChompChar('(') {
		return nil, parseError(":matchesAttr requires an attribute name and regex")
	}
	p.q.consumeWhitespace()
	key := p.q.consumeCssIdentifier()
	key, err := consumeAttributeName(p.q, key)
	if err != nil {
		return nil, err
	}
	p.q.consumeWhitespace()
	if !p.q.matchChompChar(',') {
		return nil, parseError(":matchesAttr requires an attribute name and regex")
	}
	p.q.consumeWhitespace()
	patternText, err := p.q.chompBalancedRemainder('(', ')')
	if err != nil {
		return nil, err
	}
	if patternText == "" {
		return nil, parseError(":matchesAttr requires a regex")
	}
	re, err := regexp.Compile(patternText)
	if err != nil {
		return nil, parseError("%s", err.Error())
	}
	return &evalAttributeMatching{key: asciiLower(key), pattern: re}, nil
}

func (p *queryParser) consumeRegex(pseudo string) (string, error) {
	regex, err := p.consumeParens()
	if err != nil {
		return "", err
	}
	if regex == "" {
		return "", parseError("%s(regex) query must not be empty", pseudo)
	}
	return regex, nil
}

var nthStepOffset = regexp.MustCompile(`(?i)^(([+-])?(\d+)?)n(\s*([+-])?\s*\d+)?$`)
var nthOffset = regexp.MustCompile(`^([+-])?(\d+)$`)

func (p *queryParser) cssNthChild(last, ofType bool) (evaluator, error) {
	argRaw, err := p.consumeParens()
	if err != nil {
		return nil, err
	}
	arg := asciiLower(trimAsciiWhitespace(argRaw))
	var step, offset int
	switch arg {
	case "odd":
		step, offset = 2, 1
	case "even":
		step, offset = 2, 0
	default:
		if m := nthStepOffset.FindStringSubmatch(arg); m != nil {
			if m[3] != "" {
				step, err = javaParseInt(strings.TrimPrefix(m[1], "+"))
				if err != nil {
					return nil, err
				}
			} else if m[2] == "-" {
				step = -1
			} else {
				step = 1
			}
			if m[4] != "" {
				offset, err = javaParseInt(strings.TrimPrefix(m[4], "+"))
				if err != nil {
					return nil, err
				}
			}
		} else if m := nthOffset.FindStringSubmatch(arg); m != nil {
			step = 0
			offset, err = javaParseInt(strings.TrimPrefix(m[0], "+"))
			if err != nil {
				return nil, err
			}
		} else {
			return nil, parseError("Could not parse nth-index '%s': unexpected format", arg)
		}
	}
	switch {
	case ofType && last:
		return newEvalNthLastOfType(step, offset), nil
	case ofType:
		return newEvalNthOfType(step, offset), nil
	case last:
		return newEvalNthLastChild(step, offset), nil
	}
	return newEvalNthChild(step, offset), nil
}

const (
	nestedIs = iota
	nestedNot
)

func (p *queryParser) parseNested(kind int, errMsg string) (evaluator, error) {
	group, err := p.parseNestedSelectorGroup(errMsg)
	if err != nil {
		return nil, err
	}
	inner := group.evaluator()
	if kind == nestedNot {
		return &notEvaluator{structuralEvaluator{inner: inner}}, nil
	}
	return &structuralIs{structuralEvaluator{inner: inner}}, nil
}

// structuralIs is StructuralEvaluator.Is.
type structuralIs struct{ structuralEvaluator }

func (e *structuralIs) matches(root, node, anchor *Node) bool {
	return e.inner.matches(root, node, nil)
}
func (e *structuralIs) cost() int { return 2 + e.inner.cost() }

func (p *queryParser) parseNestedSelectorGroup(errMsg string) (*selectorGroup, error) {
	if !p.q.matchChompChar('(') {
		return nil, parseError("%s", errMsg)
	}
	p.q.consumeWhitespace()
	if p.q.isEmpty() || p.q.matchesChar(')') {
		return nil, parseError("%s", errMsg)
	}
	if err := p.consumeStructuralStep(); err != nil {
		return nil, err
	}
	group, err := p.parseSelectorGroup()
	if err != nil {
		return nil, err
	}
	if !p.q.matchChompChar(')') {
		return nil, parseError("%s", errMsg)
	}
	return group, nil
}

func (p *queryParser) consumeStructuralStep() error {
	p.complexity++
	if p.complexity > maxQueryComplexity {
		return parseError("Query complexity exceeds maximum of %d", maxQueryComplexity)
	}
	return nil
}

func (p *queryParser) has() (evaluator, error) {
	group, err := p.parseNestedSelectorGroup(":has() must have a selector")
	if err != nil {
		return nil, err
	}
	return &hasEvaluator{traversals: planTraversals(group)}, nil
}

func planTraversals(group *selectorGroup) []hasTraversal {
	var traversals []hasTraversal
	var alternatives []evaluator
	startsAtSibling, descend, nextSiblingOnly := false, false, false
	for _, sel := range group.selectors {
		leading := sel.leadingCombinator
		siblings := leading == '+' || leading == '~'
		trees := len(sel.compounds) > 1 || (!siblings && leading != '>')
		nextOnly := leading == '+' && !sel.wantsNodes() && !containsByte(sel.combinators, '+') && !containsByte(sel.combinators, '~')
		if len(alternatives) > 0 && (siblings != startsAtSibling || trees != descend || nextOnly != nextSiblingOnly) {
			combined := combineAlternatives(alternatives)
			traversals = append(traversals, hasTraversal{
				evaluators:      []evaluator{combined},
				startsAtSibling: startsAtSibling,
				descend:         descend,
				nextSiblingOnly: nextSiblingOnly,
				wantsNodes:      combined.wantsNodes(),
			})
			alternatives = nil
		}
		alternatives = append(alternatives, sel.relativeEvaluator())
		startsAtSibling, descend, nextSiblingOnly = siblings, trees, nextOnly
	}
	combined := combineAlternatives(alternatives)
	traversals = append(traversals, hasTraversal{
		evaluators:      []evaluator{combined},
		startsAtSibling: startsAtSibling,
		descend:         descend,
		nextSiblingOnly: nextSiblingOnly,
		wantsNodes:      combined.wantsNodes(),
	})
	return traversals
}

func combineAlternatives(alternatives []evaluator) evaluator {
	if len(alternatives) == 1 {
		return alternatives[0]
	}
	return newOr(alternatives)
}

func containsByte(s []byte, want byte) bool {
	for _, c := range s {
		if c == want {
			return true
		}
	}
	return false
}

// attribute operator symbols, in AttributeOperator declaration order.
var attributeOperatorSymbols = []string{"=", "!=", "^=", "$=", "*=", "~=", "|="}

// cssAttributeEvaluator builds the CSS-path attribute evaluator for an operator index
// (order of attributeOperatorSymbols) and case flag.
func cssAttributeEvaluator(key, value string, operator int, flag caseSensitivity) evaluator {
	return newCssEvalAttributeValue(key, value, attributeOperator(operator), flag)
}

// peekCssAttribute reads the contents of [...] without advancing the query.
func peekCssAttribute(query string, offset int) (string, int, error) {
	start := offset + 1
	var quote byte
	depth := 1
	for pos := start; pos < len(query); pos++ {
		c := query[pos]
		if c == '\\' {
			pos++
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			}
		} else if c == '\'' || c == '"' {
			quote = c
		} else if c == ']' {
			depth--
			if depth == 0 {
				return query[start:pos], pos, nil
			}
		}
	}
	return "", 0, parseError("Did not find balanced marker at '%s'", query[start:])
}

// parseLegacyAttribute is LegacyQueryParser.attribute.
func parseLegacyAttribute(q *cssQueue, query string) (evaluator, error) {
	inner, end, err := peekCssAttribute(query, q.pos)
	if err != nil {
		return nil, err
	}
	if eval, ok, err := tryCssAttribute(inner); err != nil {
		return nil, err
	} else if ok {
		q.pos = end + 1
		return eval, nil
	}
	q.pos = end + 1
	return rawAttribute(&cssQueue{s: inner}, query)
}

func tryCssAttribute(inner string) (evaluator, bool, error) {
	probe := &cssQueue{s: inner}
	probe.consumeToAny(attributeOperatorSymbols)
	dashPrefix := probe.matches("|=")
	if probe.matches("~=") || !(dashPrefix || hasAttributeFlag(inner)) {
		return nil, false, nil
	}
	eval, err := cssAttribute(&cssQueue{s: inner})
	if err != nil {
		if dashPrefix {
			return nil, false, err
		}
		return nil, false, nil
	}
	if dashPrefix {
		return eval, true, nil
	}
	if kv, ok := eval.(*evalAttributeValue); ok && kv.flag != caseDefault {
		return eval, true, nil
	}
	return nil, false, nil
}

func hasAttributeFlag(attribute string) bool {
	trimmed := trimAsciiWhitespace(attribute)
	end := len(trimmed) - 1
	if end < 1 {
		return false
	}
	before := trimmed[end-1]
	if !isAsciiWhitespace(before) && before != '\'' && before != '"' {
		return false
	}
	flag := asciiLower(trimmed[end:])
	return flag == "i" || flag == "s"
}

// cssAttribute is QueryParser.cssAttribute with extendedValues=false.
func cssAttribute(cq *cssQueue) (evaluator, error) {
	cq.consumeWhitespace()
	prefix := cq.matchChompChar('^')
	if prefix && cq.isEmpty() {
		return &evalAttributeStarting{keyPrefix: ""}, nil
	}
	var key string
	if cq.matchChompChar('*') {
		key = "*"
	} else {
		key = cq.consumeCssIdentifier()
	}
	key, err := consumeAttributeName(cq, key)
	if err != nil {
		return nil, err
	}
	cq.consumeWhitespace()
	if cq.isEmpty() {
		if prefix {
			return &evalAttributeStarting{keyPrefix: key}, nil
		}
		if key == "*" {
			return &evalAttributeStarting{keyPrefix: ""}, nil
		}
		return &evalAttribute{key: asciiLower(key)}, nil
	}
	if prefix || key == "*" {
		return nil, parseError("Attribute value comparison requires an attribute name")
	}
	operator := -1
	for i, symbol := range attributeOperatorSymbols {
		if cq.matchChomp(symbol) {
			operator = i
			break
		}
	}
	if operator < 0 {
		return nil, parseError("Attribute operator expected")
	}
	value, flag, err := consumeAttributeValue(cq)
	if err != nil {
		return nil, err
	}
	if !cq.isEmpty() {
		return nil, parseError("Unexpected token after attribute value")
	}
	return cssAttributeEvaluator(key, value, operator, flag), nil
}

func consumeAttributeName(cq *cssQueue, key string) (string, error) {
	if key == "" {
		return "", parseError("Attribute name expected")
	}
	if cq.matchChompChar(':') {
		local := cq.consumeCssIdentifier()
		if key == "abs" && local == "" {
			return "", parseError("Absolute attribute key must have a name")
		}
		key += ":" + local
	}
	return key, nil
}

// consumeAttributeValue is QueryParser.consumeAttributeValue with extendedValues=false:
// it returns the value and the i/s case flag.
func consumeAttributeValue(cq *cssQueue) (string, caseSensitivity, error) {
	cq.consumeWhitespace()
	quoted := cq.matchesChar('\'') || cq.matchesChar('"')
	if cq.isEmpty() {
		return "", caseDefault, parseError("Attribute value expected")
	}
	value, err := cq.consumeCssValue()
	if err != nil {
		return "", caseDefault, err
	}
	flag := caseDefault
	separated := cq.consumeWhitespace()
	if !cq.isEmpty() {
		if !quoted && !separated {
			return "", caseDefault, parseError("Attribute flag must follow a quoted value or whitespace")
		}
		name := cq.consumeCssIdentifier()
		flag = attributeCase(name)
		if flag == caseDefault {
			return "", caseDefault, parseError("Unknown attribute case flag: %s", asciiLower(name))
		}
		cq.consumeWhitespace()
	}
	return value, flag, nil
}

// attributeCase maps an i/s flag name to its case sensitivity.
func attributeCase(value string) caseSensitivity {
	switch asciiLower(value) {
	case "i":
		return caseInsensitive
	case "s":
		return caseSensitive
	}
	return caseDefault
}

// rawAttribute is LegacyQueryParser.rawAttribute.
func rawAttribute(cq *cssQueue, query string) (evaluator, error) {
	key := trimAsciiWhitespace(cq.consumeToAny(attributeOperatorSymbols))
	if key == "" {
		return nil, parseError("Attribute name expected")
	}
	if asciiLower(key) == "abs:" {
		return nil, parseError("Absolute attribute key must have a name")
	}
	cq.consumeWhitespace()
	if cq.isEmpty() {
		if strings.HasPrefix(key, "^") {
			return &evalAttributeStarting{keyPrefix: asciiLower(key[1:])}, nil
		}
		if key == "*" {
			return &evalAttributeStarting{keyPrefix: ""}, nil
		}
		return &evalAttribute{key: asciiLower(key)}, nil
	}
	switch {
	case cq.matchChomp("="):
		return newEvalAttributeKeyPair(key, cq.remainder(), opEquals), nil
	case cq.matchChomp("!="):
		return newEvalAttributeKeyPair(key, cq.remainder(), opNotEquals), nil
	case cq.matchChomp("^="):
		return newEvalAttributeKeyPair(key, cq.remainder(), opStartsWith), nil
	case cq.matchChomp("$="):
		return newEvalAttributeKeyPair(key, cq.remainder(), opEndsWith), nil
	case cq.matchChomp("*="):
		return newEvalAttributeKeyPair(key, cq.remainder(), opContains), nil
	case cq.matchChomp("~="):
		re, err := regexp.Compile(cq.remainder())
		if err != nil {
			return nil, parseError("%s", err.Error())
		}
		return &evalAttributeMatching{key: asciiLower(key), pattern: re}, nil
	}
	return nil, parseError("Could not parse attribute query '%s': unexpected token at '%s'", query, cq.remainder())
}
