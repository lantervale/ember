package dom

import "iter"

// A node's children are linked: the parent holds the first and how many they are, each
// child the next and the one before it. The first child's before is the last, so that
// both ends are at hand. A node without children, and one that is nobody's child (one
// carried or generated), has no link.
//
// A comment, a doctype and an instruction are linked with the others and stand aside
// (isAside): the engine and an app's developer are given elements and texts alone, and count
// those. FirstNode, LastNode, NextNode and PreviousNode go through all.

// Children is n's children in order, in a slice of the caller's own, made at each call. So
// ask once for a loop over them, which may take them out as it goes:
//
//	for _, c := range n.Children() {
//		c.Remove()
//	}
func (n *Node) Children() []*Node {
	if n.count == 0 {
		return nil
	}

	children := make([]*Node, 0, n.count)
	for c := FirstChild(n); c != nil; c = NextSibling(c) {
		children = append(children, c)
	}

	return children
}

// ChildrenOf goes through n's children in order. The one it stands at may be taken out of
// n meanwhile, but not the one after it, which it goes to next.
func ChildrenOf(n *Node) iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		for c := FirstChild(n); c != nil; {
			next := NextSibling(c)
			if !yield(c) {
				return
			}
			c = next
		}
	}
}

// ChildCount is how many children n has.
func ChildCount(n *Node) int { return int(n.count) }

// FirstChild is n's first child, nil for none.
func FirstChild(n *Node) *Node { return readFrom(n.first) }

// LastChild is n's last child, nil for none.
func LastChild(n *Node) *Node { return readBackFrom(LastNode(n)) }

// readFrom is n, or the first node after it that does not stand aside.
func readFrom(n *Node) *Node {
	for n != nil && n.isAside() {
		n = n.next
	}

	return n
}

// readBackFrom is n, or the last node before it that does not stand aside.
func readBackFrom(n *Node) *Node {
	for n != nil && n.isAside() {
		n = PreviousNode(n)
	}

	return n
}

// FirstNode is the first node n holds, of any kind, nil for none.
func FirstNode(n *Node) *Node { return n.first }

// LastNode is the last node n holds, of any kind, nil for none.
func LastNode(n *Node) *Node {
	if n.first == nil {
		return nil
	}

	return n.first.before
}

// NextNode is the node after n under its parent, of any kind, nil for none.
func NextNode(n *Node) *Node { return n.next }

// PreviousNode is the node before n under its parent, of any kind, nil for none.
func PreviousNode(n *Node) *Node {
	if n.before == nil || n.before.next != n {
		return nil
	}

	return n.before
}

// ChildAt is n's child at place at, from 0, nil past the last.
func ChildAt(n *Node, at int) *Node {
	if at >= int(n.count) {
		return nil
	}

	c := FirstChild(n)
	for range at {
		c = NextSibling(c)
	}

	return c
}

// NextSibling is the child after n under its parent, nil for none.
func NextSibling(n *Node) *Node { return readFrom(n.next) }

// PreviousSibling is the child before n under its parent, nil for none.
func PreviousSibling(n *Node) *Node { return readBackFrom(PreviousNode(n)) }

// FamilyOf is the node n is a child of, nil for none (IsChild), to count n among its siblings. The
// top of a page, and what stands in a fragment, have siblings as any child, though the engine finds
// no parent above them (ParentOf).
func FamilyOf(n *Node) *Node {
	if !IsChild(n) {
		return nil
	}

	return n.parent
}

// IsChild reports whether n is among its parent's children: one carried or generated has a
// parent and is not.
func IsChild(n *Node) bool { return n.before != nil }

// PlaceOf is the node's place among its parent's children, -1 without one.
func PlaceOf(n *Node) int {
	if !IsChild(n) {
		return -1
	}

	return n.place()
}

// place is n's place among its parent's children, counted from the nearer end; of a node that
// stands aside, the place of the child after it.
func (n *Node) place() int {
	others := int(n.parent.count)
	if !n.isAside() {
		others--
	}

	up, down := PreviousSibling(n), NextSibling(n)
	for steps := 0; ; steps++ {
		if up == nil {
			return steps
		}
		if down == nil {
			return others - steps
		}
		up, down = PreviousSibling(up), NextSibling(down)
	}
}

// counts notes that the child c came to n, or went from it.
func (n *Node) counts(c *Node, by int32) {
	if !c.isAside() {
		n.count += by
	}
}

// linkLast makes c the last child of n.
func (n *Node) linkLast(c *Node) {
	c.parent = n
	if c.pipe.holds {
		Hold(n)
	}
	if c.pipe.tied {
		n.noteTies()
	}
	if c.pipe.numbers {
		Number(n)
		n.changed(Numbers)
	}
	n.counts(c, 1)
	if n.first == nil {
		n.first, c.before = c, c
		return
	}

	last := n.first.before
	last.next, c.before = c, last
	n.first.before = c
}

// linkBefore makes c the child of n just before next.
func (n *Node) linkBefore(c, next *Node) {
	c.parent = n
	if c.pipe.holds {
		Hold(n)
	}
	if c.pipe.tied {
		n.noteTies()
	}
	if c.pipe.numbers {
		Number(n)
		n.changed(Numbers)
	}
	n.counts(c, 1)
	c.next, c.before = next, next.before
	if n.first == next {
		n.first = c
	} else {
		next.before.next = c
	}
	next.before = c
}

// Descendants goes through all that n holds, at any depth, in the order of the page: each
// child, then what it holds. The program may change the page as it goes: a node taken out
// before its turn is passed over with all it holds, and one put in where the walk already
// is may not be seen.
func (n *Node) Descendants() iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		n.descend(n, yield)
	}
}

// descend goes through what n holds, for a walk of all that top holds. It keeps a list of
// the children, so that whichever of them goes, those after it are still found.
func (n *Node) descend(top *Node, yield func(*Node) bool) bool {
	for _, c := range n.Children() {
		if c.parent != n || !c.isIn(top) {
			continue
		}
		if !yield(c) {
			return false
		}
		if c.parent == n && !c.descend(top, yield) {
			return false
		}
	}

	return true
}

// ByID is the first element that n holds, at any depth, with that id, nil for none, and
// for an empty id.
func (n *Node) ByID(id string) *Node {
	if id == "" {
		return nil
	}

	for c := range ChildrenOf(n) {
		if c.ID() == id {
			return c
		}
		if found := c.ByID(id); found != nil {
			return found
		}
	}

	return nil
}

// unlink takes the child c out of n's children, and its box from it.
func (n *Node) unlink(c *Node) {
	if c.pipe.holds {
		n.changed(HeldGone)
	}
	if c.pipe.tied {
		c.endTiesOut()
	}
	if c.pipe.numbers {
		n.changed(Numbers)
	}
	next := c.next
	if n.first == c {
		n.first = next
	} else {
		c.before.next = next
	}
	if next != nil {
		next.before = c.before
	} else if n.first != nil {
		n.first.before = c.before
	}
	n.counts(c, -1)

	c.parent, c.next, c.before, c.pipe.Placed = nil, nil, nil, nil
}
