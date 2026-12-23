package selectors

import "github.com/lantervale/ember/ui/internal/dom"

// placeAmong is e's place among its parent's element children, of its
// type only when sameType, counted from the first (dir 1) or the last
// (dir -1), from 1; 0 without a parent.
func placeAmong(e *dom.Node, dir int, sameType bool) int {
	p := e.Parent()
	if p == nil {
		return 0
	}
	kids := p.Children()
	i, end := 0, len(kids)
	if dir < 0 {
		i, end = len(kids)-1, -1
	}
	n := 0
	for ; i != end; i += dir {
		c := kids[i]
		if c.IsText() || sameType && c.Tag() != e.Tag() {
			continue
		}
		n++
		if c == e {
			return n
		}
	}
	return 0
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

// childIndex is e's place among its parent's element children, from 1; 0
// without a parent.
func childIndex(e *dom.Node) int {
	p := e.Parent()
	if p == nil {
		return 0
	}
	i := 0
	for _, c := range p.Children() {
		if c.IsText() {
			continue
		}
		i++
		if c == e {
			return i
		}
	}
	return 0
}

// edgeChild reports whether e is its parent's first (dir 1) or last (dir
// -1) element child; text nodes don't count.
func edgeChild(e *dom.Node, dir int) bool {
	p := e.Parent()
	if p == nil {
		return false
	}
	kids := p.Children()
	i, end := 0, len(kids)
	if dir < 0 {
		i, end = len(kids)-1, -1
	}
	for ; i != end; i += dir {
		if !kids[i].IsText() {
			return kids[i] == e
		}
	}
	return false
}
