package dom

import (
	"slices"
	"sync/atomic"
)

// An element taken out of its page has no style there, as in a browser: back in it, it is
// styled as one that is new, and nothing on it moves from what it showed before. Its style goes
// when css next runs, and with it that of all it holds. One put back under the parent it was
// styled under before then keeps it, so that a list put in another order restyles its rows and
// not what they hold; that it was out is noted all the same (Returned).

// place is where an element was styled: under parent, the times its children had been
// restyled when the element left it.
type place struct {
	parent *Node
	styled uint16
}

// unstyled is the place of an element whose style went.
//
//nolint:gochecknoglobals // it says nothing of any one element
var unstyled = &place{}

// returns counts the elements put back in any tree.
//
//nolint:gochecknoglobals // as changes
var returns atomic.Uint64

// Returns counts the elements taken out of any tree and put in one again so far.
func Returns() uint64 { return returns.Load() }

// Returned reports whether n was taken out and put in again since css last styled it.
func (p *Pipeline) Returned() bool { return p.returned }

// leaves notes that n, styled under parent, is taken out from there.
func (n *Node) leaves(parent *Node) {
	if n.IsText() || n.pipe.Style == nil || n.pipe.left != nil {
		return
	}

	n.pipe.left = &place{parent: parent, styled: parent.pipe.childrenStyled}
	parent.pipe.setGone(append(parent.pipe.gone(), n))
}

// enters flags n, just put under parent, as moved, unless it is back under the parent it
// was styled under before css saw it gone: nothing above it changed that css was not told.
func (n *Node) enters(parent *Node) {
	left := n.pipe.left
	if left == nil {
		return
	}

	n.pipe.returned = true
	returns.Add(1)
	if left.parent == parent && left.styled == parent.pipe.childrenStyled {
		n.pipe.left = nil
		parent.pipe.dropBack()

		return
	}

	n.changed(Moved)
	n.mark(DirtyTree)
}

func (p *Pipeline) gone() []*Node {
	if p.rare == nil || p.rare.below == nil {
		return nil
	}

	return p.rare.below.gone
}

func (p *Pipeline) setGone(nodes []*Node) {
	if p.keepsBelow(nodes != nil) {
		p.rare.below.gone = nodes
	}
}

// dropBack takes off the end of the list of what left those that are back where they were
// styled: some taken out and put back leave none behind, however often.
func (p *Pipeline) dropBack() {
	gone := p.gone()
	last := len(gone)
	for last > 0 && gone[last-1].pipe.left == nil {
		last--
		gone[last] = nil
	}
	p.setGone(gone[:last])
}

// TakeGone gives the elements taken out of p's node since the last call that css has not styled
// elsewhere since, and forgets them.
func (p *Pipeline) TakeGone() []*Node {
	gone := p.gone()
	if len(gone) == 0 {
		return nil
	}
	p.setGone(nil)

	return slices.DeleteFunc(gone, func(n *Node) bool { return n.pipe.left == nil })
}

// putBack notes that n was put in where it stands, which takes it out first, as in a browser.
func (n *Node) putBack() {
	if n.IsText() || n.pipe.Style == nil {
		return
	}

	n.pipe.returned = true
	returns.Add(1)
	n.mark(DirtyStyle)
}

// SettleGone notes that css took its style from p's node, which is out of the page or hidden:
// wherever it is put in next is another place than the one it was styled in.
func (p *Pipeline) SettleGone() { p.left, p.returned = unstyled, false }

// PutInAgain has n, which lost its style, be styled as put in where it stands, in what is in no
// page yet. It does nothing for one that stands in nothing.
func PutInAgain(n *Node) {
	if n.parent == nil {
		return
	}

	n.changed(Moved)
	n.mark(DirtyStyle | DirtyTree)
}

// MoveBefore moves node, in the tree of parent, to just before a child of parent, or to the
// end for nil. It was never out: what moves on it goes on.
func MoveBefore(parent, node, before *Node) {
	returned := node.pipe.returned
	if before == nil {
		parent.Append(node)
	} else {
		parent.InsertBefore(node, before)
	}
	node.pipe.returned = returned
}
