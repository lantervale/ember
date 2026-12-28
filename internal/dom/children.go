package dom

import "iter"

// A node's children are linked: the parent holds the first and how many they are, each
// child the next and the one before it. The first child's before is the last, so that
// both ends are at hand. A node without children, and one that is nobody's child (one
// carried or generated), has no link.

// Children is n's children in order, in a slice of the caller's own, made at each call. So
// ask once for a loop over them, which may take them out as it goes:
//
//	for _, c := range n.Children() {
//		c.Remove()
//	}
func (n *Node) Children() []*Node {
	if n.first == nil {
		return nil
	}

	children := make([]*Node, 0, n.count)
	for c := n.first; c != nil; c = c.next {
		children = append(children, c)
	}

	return children
}

// ChildrenOf goes through n's children in order. The one it stands at may be taken out of
// n meanwhile, but not the one after it, which it goes to next.
func ChildrenOf(n *Node) iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		for c := n.first; c != nil; {
			next := c.next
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
func FirstChild(n *Node) *Node { return n.first }

// LastChild is n's last child, nil for none.
func LastChild(n *Node) *Node {
	if n.first == nil {
		return nil
	}

	return n.first.before
}

// ChildAt is n's child at place at, from 0, nil past the last.
func ChildAt(n *Node, at int) *Node {
	if at >= int(n.count) {
		return nil
	}

	c := n.first
	for range at {
		c = c.next
	}

	return c
}

// NextSibling is the child after n under its parent, nil for none.
func NextSibling(n *Node) *Node { return n.next }

// PreviousSibling is the child before n under its parent, nil for none.
func PreviousSibling(n *Node) *Node {
	if n.before == nil || n.before.next != n {
		return nil
	}

	return n.before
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

func (n *Node) Index() int { return PlaceOf(n) }

// place is n's place among its parent's children, counted from the nearer end.
func (n *Node) place() int {
	up, down := PreviousSibling(n), n.next
	for steps := 0; ; steps++ {
		if up == nil {
			return steps
		}
		if down == nil {
			return int(n.parent.count) - 1 - steps
		}
		up, down = PreviousSibling(up), down.next
	}
}

// linkLast makes c the last child of n.
func (n *Node) linkLast(c *Node) {
	c.parent = n
	if c.pipe.holds {
		Hold(n)
	}
	n.count++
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
	n.count++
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
	n.count--

	c.parent, c.next, c.before, c.pipe.Placed = nil, nil, nil, nil
}
