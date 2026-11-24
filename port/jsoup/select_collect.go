// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "strings"

// Ports of Collector.java, Selector.java, EvaluatorInternals.java and Elements.java
// for the stdio seam: collect the elements matching an evaluator, in document order.

// elements is org/jsoup/select/Elements: a list of matched elements.
type elements []*Node

func (els elements) outerHTML() string {
	var sb strings.Builder
	for _, el := range els {
		sb.WriteString(outerHTML(el))
	}
	return sb.String()
}

// elementStream is Element.stream(): root and every descendant element, in document order.
func elementStream(root *Node) []*Node {
	var out []*Node
	nodeTraverse(nodeVisitorFunc(func(n *Node, depth int) {
		if isElementNode(n) {
			out = append(out, n)
		}
	}), root)
	return out
}

// streamEvaluator is EvaluatorInternals.stream for legacy mode: test every candidate
// against the evaluator with root as the query context.
func streamEvaluator(e evaluator, root *Node, candidates []*Node) []*Node {
	e.reset()
	out := make([]*Node, 0, len(candidates))
	for _, node := range candidates {
		if e.matches(root, node, nil) {
			out = append(out, node)
		}
	}
	return out
}

// collectElements is Collector.collect.
func collectElements(e evaluator, root *Node) elements {
	found := streamEvaluator(e, root, elementStream(root))
	e.reset()
	return elements(found)
}

// collectFirst is Collector.findFirst.
func collectFirst(e evaluator, root *Node) *Node {
	e.reset()
	for _, node := range elementStream(root) {
		if e.matches(root, node, nil) {
			e.reset()
			return node
		}
	}
	e.reset()
	return nil
}

// selectQuery is Selector.select(query, root) in legacy query mode.
func selectQuery(query string, root *Node) (elements, error) {
	e, err := parseQuery(query)
	if err != nil {
		return nil, err
	}
	return collectElements(e, root), nil
}

// Select is Selector.select(query, root), serialised one outerHtml() + "\n" per match.
func Select(query string, root *Node) (string, error) {
	els, err := selectQuery(query, root)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, el := range els {
		sb.WriteString(outerHTML(el))
		sb.WriteString("\n")
	}
	return sb.String(), nil
}

// evaluatorOf is Selector.evaluatorOf(query).
func evaluatorOf(query string) (evaluator, error) {
	return parseQuery(query)
}
