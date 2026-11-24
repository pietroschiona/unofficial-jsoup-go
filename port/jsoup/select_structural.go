// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

// Ports of CombiningEvaluator.java, StructuralEvaluator.java and HasEvaluator.java.
// Legacy query mode (the driver default) is implemented; the Web-mode branches are
// not part of this pair's observable contract.

type combiningEvaluator struct {
	evaluators []evaluator
	num        int
	totalCost  int
	wants      bool
}

func newCombining(evs []evaluator) combiningEvaluator {
	c := combiningEvaluator{}
	c.update(evs)
	return c
}

func (c *combiningEvaluator) update(evs []evaluator) {
	c.evaluators = evs
	c.num = len(evs)
	c.totalCost = 0
	c.wants = false
	for _, e := range evs {
		c.totalCost += e.cost()
		if e.wantsNodes() {
			c.wants = true
		}
	}
}

func (c *combiningEvaluator) wantsNodes() bool { return c.wants }
func (c *combiningEvaluator) reset() {
	for _, e := range c.evaluators {
		e.reset()
	}
}
func (c *combiningEvaluator) cost() int { return c.totalCost }

// andEvaluator is CombiningEvaluator.And.
type andEvaluator struct {
	combiningEvaluator
}

func newAnd(evs []evaluator) *andEvaluator {
	e := &andEvaluator{}
	e.update(evs)
	return e
}

func (e *andEvaluator) matches(root, node, anchor *Node) bool {
	for _, ev := range e.evaluators {
		if !ev.matches(root, node, anchor) {
			return false
		}
	}
	return true
}

// orEvaluator is CombiningEvaluator.Or.
type orEvaluator struct {
	combiningEvaluator
}

func newOr(evs []evaluator) *orEvaluator {
	e := &orEvaluator{}
	e.update(evs)
	return e
}

func (e *orEvaluator) matches(root, node, anchor *Node) bool {
	for _, ev := range e.evaluators {
		if ev.matches(root, node, anchor) {
			return true
		}
	}
	return false
}

// structuralEvaluator is the StructuralEvaluator base.
type structuralEvaluator struct {
	baseEvaluator
	inner evaluator
}

func (e *structuralEvaluator) wantsNodes() bool { return e.inner.wantsNodes() }
func (e *structuralEvaluator) reset()           { e.inner.reset() }

// notEvaluator is StructuralEvaluator.Not.
type notEvaluator struct {
	structuralEvaluator
}

func (e *notEvaluator) matches(root, node, anchor *Node) bool {
	return node != nil && !e.inner.matches(root, node, nil)
}
func (e *notEvaluator) cost() int { return 2 + e.inner.cost() }

// ancestorEvaluator is StructuralEvaluator.Ancestor.
type ancestorEvaluator struct {
	structuralEvaluator
}

func (e *ancestorEvaluator) matches(root, node, anchor *Node) bool {
	if node == nil || node == root {
		return false
	}
	for parent := node.parent; parent != nil; parent = parent.parent {
		if e.inner.matches(root, parent, anchor) {
			return true
		}
		if parent == root {
			break
		}
	}
	return false
}
func (e *ancestorEvaluator) cost() int { return 8 * e.inner.cost() }

// previousSiblingEvaluator is StructuralEvaluator.PreviousSibling.
type previousSiblingEvaluator struct {
	structuralEvaluator
}

func (e *previousSiblingEvaluator) matches(root, node, anchor *Node) bool {
	if node == nil || node == root {
		return false
	}
	for sib := node.firstSibling(); sib != nil; sib = sib.nextSibling() {
		if sib == node {
			break
		}
		if e.inner.matches(root, sib, anchor) {
			return true
		}
	}
	return false
}
func (e *previousSiblingEvaluator) cost() int { return 3 * e.inner.cost() }

// immediatePreviousSiblingEvaluator is StructuralEvaluator.ImmediatePreviousSibling.
type immediatePreviousSiblingEvaluator struct {
	structuralEvaluator
}

func (e *immediatePreviousSiblingEvaluator) matches(root, node, anchor *Node) bool {
	if node == nil || node == root {
		return false
	}
	prev := node.previousElementSibling()
	return prev != nil && e.inner.matches(root, prev, anchor)
}
func (e *immediatePreviousSiblingEvaluator) cost() int { return 2 + e.inner.cost() }

// immediateParentRun is StructuralEvaluator.ImmediateParentRun: the "a > b > c" chain.
type immediateParentRun struct {
	structuralEvaluator
	evaluators []evaluator
	totalCost  int
	wants      bool
}

func newImmediateParentRun(first evaluator) *immediateParentRun {
	r := &immediateParentRun{}
	r.add(first)
	return r
}

func (r *immediateParentRun) add(e evaluator) {
	r.evaluators = append(r.evaluators, e)
	r.totalCost += e.cost()
	if e.wantsNodes() {
		r.wants = true
	}
}

func (r *immediateParentRun) matches(root, node, anchor *Node) bool {
	if node == root {
		return false
	}
	for i := len(r.evaluators) - 1; i >= 0; i-- {
		if node == nil {
			return false
		}
		if !r.evaluators[i].matches(root, node, anchor) {
			return false
		}
		if i > 0 {
			node = node.parent
		}
	}
	return true
}

func (r *immediateParentRun) wantsNodes() bool { return r.wants }
func (r *immediateParentRun) cost() int        { return r.totalCost }
func (r *immediateParentRun) reset() {
	for _, e := range r.evaluators {
		e.reset()
	}
}

// queryRoot anchors a leading-combinator query to its query context.
type queryRoot struct{ baseEvaluator }

func (e *queryRoot) matches(root, node, anchor *Node) bool { return root == node }
func (e *queryRoot) cost() int                             { return 1 }

// relativeAnchor is StructuralEvaluator.RelativeAnchor: matches only the anchor node
// passed down by a relative traversal.
type relativeAnchor struct{ baseEvaluator }

func (e *relativeAnchor) matches(root, node, anchor *Node) bool {
	return node != nil && node == anchor
}
func (e *relativeAnchor) cost() int { return 1 }

// hasEvaluator is HasEvaluator.
type hasEvaluator struct {
	baseEvaluator
	selector   string
	traversals []hasTraversal
}

type hasTraversal struct {
	evaluators      []evaluator
	startsAtSibling bool
	descend         bool
	nextSiblingOnly bool
	wantsNodes      bool
}

func (e *hasEvaluator) matches(root, node, anchor *Node) bool {
	if !isElementNode(node) {
		return false
	}
	subject := node
	// legacy: the element under test becomes the query context
	ctx := subject
	defer e.reset()
	for i := range e.traversals {
		if e.traversals[i].findMatch(ctx, subject) {
			return true
		}
	}
	return false
}

func (e *hasEvaluator) reset() {
	for i := range e.traversals {
		for _, ev := range e.traversals[i].evaluators {
			ev.reset()
		}
	}
}

func (e *hasEvaluator) wantsNodes() bool {
	for i := range e.traversals {
		if e.traversals[i].wantsNodes {
			return true
		}
	}
	return false
}

func (e *hasEvaluator) cost() int {
	total := 0
	for i := range e.traversals {
		for _, ev := range e.traversals[i].evaluators {
			total += ev.cost()
		}
	}
	return 10 * total
}

func (t *hasTraversal) findMatch(root, subject *Node) bool {
	start := t.first(subject)
	for start != nil {
		candidates := []*Node{start}
		if t.descend {
			candidates = preorderNodes(start)
			if !t.startsAtSibling && len(candidates) > 0 {
				candidates = candidates[1:] // traversal restarts after the subject
			}
		}
		for _, candidate := range candidates {
			for _, ev := range t.evaluators {
				if ev.matches(root, candidate, subject) {
					return true
				}
			}
		}
		start = t.next(start)
	}
	return false
}

func (t *hasTraversal) first(subject *Node) *Node {
	if !t.startsAtSibling {
		child := subject.firstChild()
		if t.descend && child != nil {
			return subject
		}
		return child
	}
	if t.nextSiblingOnly || (!t.descend && !t.wantsNodes) {
		return subject.nextElementSibling()
	}
	return subject.nextSibling()
}

func (t *hasTraversal) next(start *Node) *Node {
	if t.nextSiblingOnly || (t.descend && !t.startsAtSibling) {
		return nil
	}
	if t.startsAtSibling && !t.descend && !t.wantsNodes {
		return start.nextElementSibling()
	}
	return start.nextSibling()
}

// preorderNodes returns start and its descendants in document order.
func preorderNodes(start *Node) []*Node {
	out := []*Node{start}
	for _, c := range start.children {
		out = append(out, preorderNodes(c)...)
	}
	return out
}
