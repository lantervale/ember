package selectors

import "github.com/lantervale/ember/internal/dom"

// placeAmong is e's place among its parent's element children, of its
// type only when sameType, counted from the first (dir 1) or the last
// (dir -1), from 1; 0 without a parent.
func placeAmong(e *dom.Node, dir int, sameType bool) int {
	if !dom.IsChild(e) {
		return 0
	}
	n := 1
	for c := beside(e, -dir); c != nil; c = beside(c, -dir) {
		if !c.IsText() && (!sameType || dom.TagOf(c) == dom.TagOf(e)) {
			n++
		}
	}
	return n
}

// nth reports whether the element child at place i, from 1, is a·n+b for
// some n ≥ 0.
func nth(a, b, i int) bool {
	if i < 1 {
		return false
	}
	if a == 0 {
		return i == b
	}
	return (i-b)%a == 0 && (i-b)/a >= 0
}

// edgeChild reports whether e is its parent's first (dir 1) or last (dir
// -1) element child; text nodes don't count.
func edgeChild(e *dom.Node, dir int) bool {
	if !dom.IsChild(e) {
		return false
	}
	for c := beside(e, -dir); c != nil; c = beside(c, -dir) {
		if !c.IsText() {
			return false
		}
	}
	return true
}

// beside is the child after c (dir 1) or before it (dir -1).
func beside(c *dom.Node, dir int) *dom.Node {
	if dir < 0 {
		return dom.PreviousSibling(c)
	}
	return dom.NextSibling(c)
}
