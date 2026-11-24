// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

// Ports of NodeTraversor.java and NodeVisitor.java: depth-first walk of a node and
// all of its descendants, in document order.

type filterResult int

const (
	filterContinue filterResult = iota
	filterSkipChildren
	filterSkipEntirely
	filterStop
)

type nodeVisitor interface {
	head(n *Node, depth int)
	tail(n *Node, depth int)
}

// nodeVisitorFunc adapts a callback to a head-only NodeVisitor.
type nodeVisitorFunc func(n *Node, depth int)

func (f nodeVisitorFunc) head(n *Node, depth int) { f(n, depth) }
func (f nodeVisitorFunc) tail(n *Node, depth int) {}

func nodeTraverse(visitor nodeVisitor, root *Node) {
	if root == nil {
		return
	}
	visitor.head(root, 0)
	for _, child := range root.children {
		nodeTraverse(visitor, child)
	}
	visitor.tail(root, 0)
}
