package dom

import "iter"

// A restyle and a layout go to the children that changed. Among many siblings the
// parent lists those, so that one that changed does not cost a walk past all the
// others. A parent with something marked below and no list has them all walked: one of
// few children, one with many of them marked, one whose children came or went, and one
// that a restyle went through whole. So what is not listed is never missed.

const (
	// listsFrom is how many children a parent has before it lists the marked ones.
	listsFrom = 32
	// listsShare is the share of its children, one in so many, that it lists at most.
	listsShare = 8
)

// MarkAbove tells the ancestors of n that something below them changed, each which of
// its children it stands under.
func MarkAbove(n *Node) {
	for c, p := n, n.parent; p != nil; c, p = p, p.parent {
		p.markBelow(c)
	}
}

// markBelow notes that the child c of n, or something below it, is marked.
func (n *Node) markBelow(c *Node) {
	clean := n.pipe.Dirty&DirtyDescendant == 0
	n.pipe.Dirty |= DirtyDescendant
	if c.pipe.listed || int(n.count) < listsFrom || !IsChild(c) {
		return
	}

	listed := n.pipe.marked()
	if listed == nil && !clean {
		return
	}
	if len(listed) >= int(n.count)/listsShare {
		WalkAll(n)
		return
	}
	c.pipe.listed = true
	n.pipe.setMarked(append(listed, c))
}

// WalkAll has all the children of n walked until nothing below it is marked: some may be
// marked that no list names.
func WalkAll(n *Node) {
	for _, c := range n.pipe.marked() {
		c.pipe.listed = false
	}
	n.pipe.setMarked(nil)
}

// KeepBelow notes that something below n is still marked.
func KeepBelow(n *Node) { n.pipe.Dirty |= DirtyDescendant }

// ClearBelow notes that nothing below n is marked any more.
func ClearBelow(n *Node) {
	n.pipe.Dirty &^= DirtyDescendant
	WalkAll(n)
}

// ListsMarked reports whether n lists the children marked, so that MarkedOf goes to them
// alone.
func ListsMarked(n *Node) bool {
	return n.pipe.Dirty&DirtyTree == 0 && n.pipe.marked() != nil
}

// MarkedOf goes through the children of n that are marked, or have something marked below,
// in no order, where n lists them, and through all of them in order where it does not.
// Those marked meanwhile are not seen.
func MarkedOf(n *Node) iter.Seq[*Node] {
	if !ListsMarked(n) {
		return ChildrenOf(n)
	}
	listed := n.pipe.marked()

	return func(yield func(*Node) bool) {
		for _, c := range listed {
			if !yield(c) {
				return
			}
		}
	}
}

func (p *Pipeline) marked() []*Node {
	if p.rare == nil || p.rare.below == nil {
		return nil
	}

	return p.rare.below.marked
}

func (p *Pipeline) setMarked(listed []*Node) {
	if p.keepsBelow(listed != nil) {
		p.rare.below.marked = listed
	}
}
