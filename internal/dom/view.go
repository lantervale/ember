package dom

import (
	"iter"
	"slices"
)

// The engine draws a page through a view of its own of the tree: what is drawn inside a
// node (Drawn), and the node it is drawn in (DrawnIn). Styles are inherited, boxes laid
// out and painted by it. Selectors read the tree itself.

// Drawn is what is drawn inside n, in order: its ::backdrop, its ::before, its children as
// they show, its ::after, then what the engine carries in it (Carry). The backdrop, of an
// element in the top layer, is laid out against the viewport and painted under n.
func Drawn(n *Node) iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		drawn(n, yield)
	}
}

func drawn(n *Node, yield func(*Node) bool) bool {
	for _, first := range [...]*Node{n.pipe.Backdrop(), n.pipe.Before} {
		if first != nil && !yield(first) {
			return false
		}
	}
	if !eachShown(n, yield) {
		return false
	}
	if after := n.pipe.After; after != nil && !yield(after) {
		return false
	}
	for _, c := range Carried(n) {
		if !yield(c) {
			return false
		}
	}

	return true
}

// SameDrawn reports whether kept is what is drawn inside n.
func SameDrawn(n *Node, kept []*Node) bool {
	at := 0
	same := drawn(n, func(c *Node) bool {
		is := at < len(kept) && kept[at] == c
		at++

		return is
	})

	return same && at == len(kept)
}

// DrawnIn is the node n is drawn in, whose style it inherits; nil for the root.
func DrawnIn(n *Node) *Node { return ParentOf(n) }

// Shown is n's children in the order they show: as written, without those never drawn, but
// in a details, whose summary stands first wherever it is written. An element that covers what
// it holds (Covers) shows none.
func Shown(n *Node) iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		eachShown(n, yield)
	}
}

func eachShown(n *Node, yield func(*Node) bool) bool {
	if Covers(n) {
		return true
	}
	var summary *Node
	if n.tag == Details {
		summary = FirstDiscloser(n)
	}
	if summary != nil && !yield(summary) {
		return false
	}
	for c := range ChildrenOf(n) {
		if c == summary || Undrawn(c) {
			continue
		}
		if !yield(c) {
			return false
		}
	}

	return true
}

// WalkShown visits n and its descendants as Walk does, a details' summary
// before the rest of it.
func WalkShown(n *Node, fn func(*Node) bool) {
	if !fn(n) {
		return
	}
	for c := range Shown(n) {
		WalkShown(c, fn)
	}
}

// WalkStyled visits n and its descendants as Walk does, and what they carry: every node
// that css styles but the generated ones, and those never drawn, which a selector may read
// from beside, without what they hold, nor what a canvas or a frame covers. The shapes of an svg
// are among them, styled or not.
func WalkStyled(n *Node, fn func(*Node) bool) {
	if !fn(n) || Undrawn(n) || Covers(n) && n.tag != Svg {
		return
	}
	for c := range ChildrenOf(n) {
		WalkStyled(c, fn)
	}
	for _, c := range Carried(n) {
		WalkStyled(c, fn)
	}
}

// FirstDiscloser is the first child of the disclosure n that opens it, nil
// for none.
func FirstDiscloser(n *Node) *Node {
	for c := range ChildrenOf(n) {
		if BehaviourOf(c) == Discloser {
			return c
		}
	}

	return nil
}

// DrawnBefore reports whether a comes before b in the order nodes are drawn inside one
// another (Drawn), a node before what it holds.
func DrawnBefore(a, b *Node) bool {
	deepA, deepB := depthOf(a), depthOf(b)
	x, y := above(a, deepA-deepB), above(b, deepB-deepA)
	if x == y {
		return deepA < deepB
	}

	in, other := DrawnIn(x), DrawnIn(y)
	for in != other {
		x, y = in, other
		in, other = DrawnIn(x), DrawnIn(y)
	}
	if in == nil {
		return false
	}

	return drawnFirst(in, x, y)
}

// drawnFirst reports whether x is drawn before y, both drawn in n.
func drawnFirst(n, x, y *Node) bool {
	if plainChild(x) && plainChild(y) {
		// from both at once, as they are mostly close to one another among many
		for p, q := x.next, y.next; p != nil || q != nil; {
			if p == y || q == x {
				return p == y
			}
			if p != nil {
				p = p.next
			}
			if q != nil {
				q = q.next
			}
		}
	}

	for c := range Drawn(n) {
		if c == x || c == y {
			return c == x
		}
	}

	return false
}

// plainChild reports a child that is drawn where it stands among the others: none that is
// generated, nor the summary a disclosure draws first.
func plainChild(n *Node) bool { return n.gen == NoPseudo && BehaviourOf(n) != Discloser }

// depthOf is how many nodes n is drawn in, one inside another.
func depthOf(n *Node) int {
	depth := 0
	for n = DrawnIn(n); n != nil; n = DrawnIn(n) {
		depth++
	}

	return depth
}

// above is the node that n is drawn in, so many levels up; n itself for none or fewer.
func above(n *Node, levels int) *Node {
	for range levels {
		n = DrawnIn(n)
	}

	return n
}

// Carry has n draw c over all it holds, though c is none of its children: what the engine
// shows of its own on a page, as the box of a title. c inherits from n, and selectors match
// it under n, but nothing that reads the tree finds it. Drop takes it back.
func Carry(n, c *Node) {
	c.parent = n
	n.pipe.SetCarried(append(n.pipe.Carried(), c))
	c.enters(n)
	c.mark(DirtyStyle)
	n.mark(DirtyLayout)
}

// Drop takes c out of the node that carries it; nothing for a node none does.
func Drop(c *Node) {
	n := c.parent
	if n == nil {
		return
	}
	at := slices.Index(n.pipe.Carried(), c)
	if at < 0 {
		return
	}

	n.pipe.SetCarried(slices.Delete(slices.Clone(n.pipe.Carried()), at, at+1))
	c.leaves(n)
	c.parent, c.pipe.Placed = nil, nil
	n.mark(DirtyLayout)
}

// Carried is what n carries.
func Carried(n *Node) []*Node { return n.pipe.Carried() }
