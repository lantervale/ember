package dom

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
	for c, p := n, ParentOf(n); p != nil; c, p = p, ParentOf(p) {
		p.markBelow(c)
		if p.tag == Svg {
			p.redrawn()
		}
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

// Marked is a walk of the children of a node that are marked, or have something marked
// below. It is a value and not a function to range over, which would go to the heap at each
// parent a restyle passes: there are two ways through, chosen as it runs.
//
//	for marked := dom.MarkedOf(n); marked.More(); {
//		visit(marked.Child())
//	}
type Marked struct {
	listed []*Node
	child  *Node
}

// MarkedOf walks the marked children of n, in no order, where n lists them, and all of them in
// order where it does not. Those marked meanwhile are not seen, and the child it stands at
// may be taken out.
func MarkedOf(n *Node) Marked {
	if ListsMarked(n) {
		return Marked{listed: n.pipe.marked()}
	}

	return Marked{child: n.first}
}

// More reports whether a child is left. It is asked before each, and passes over what stands
// aside: MarkedOf does not, so as to be inlined where a restyle comes to a parent.
func (m *Marked) More() bool {
	m.child = readFrom(m.child)

	return m.child != nil || len(m.listed) > 0
}

// Child is the next child.
func (m *Marked) Child() *Node {
	if c := m.child; c != nil {
		m.child = c.next

		return c
	}

	c := m.listed[0]
	m.listed = m.listed[1:]

	return c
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
