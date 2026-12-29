package dom

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// Dirty says what a change needs redone.
type Dirty uint8

const (
	// DirtyStyle: the node's own style is to recompute (its id, classes,
	// attributes, style or state changed, or it was added).
	DirtyStyle Dirty = 1 << iota
	// DirtyTree: siblings or descendants may match other selectors now
	// (a child added or removed; an id, class or attribute changed, which
	// Changed names).
	DirtyTree
	// DirtyLayout: the node's box is to lay out again (its text, children
	// or attributes changed, or css found a change layout reads).
	DirtyLayout
	// DirtyDescendant: some node below is dirty; once css has run, some
	// node below needs layout.
	DirtyDescendant
	// DirtyState: the node's pseudo-class state changed; its descendants
	// may match other selectors when some combinator reads that state.
	DirtyState
	// DirtyStyleText: the text of the node's style attribute changed. It is apart from
	// DirtyTree, as a page may set a style each frame and few selectors read [style]:
	// css takes it for StyleChanged where one does.
	DirtyStyleText
)

const (
	// Children is the Changed key of a child added or removed.
	Children = "+"
	// Moved is the Changed key of an element styled in another place than the one it is
	// put in: what stands above the elements it holds is not what they were styled under.
	Moved = "moved"
	// HeldGone is the Changed key of an element out of which one was taken that the
	// Document listed, or that held one it listed (Hold).
	HeldGone = "held gone"
	// Numbers is the Changed key of an element that one that numbers was put in or taken out
	// of, or one that holds such an element (Number).
	Numbers = "numbers"
	// BarsMoved is the Changed key of a scroll container whose bars have another part under the
	// pointer, or pressed.
	BarsMoved = ":scrollbar"
	// ThumbMoved is the Changed key of one where that part is or was a thumb, which darkens.
	ThumbMoved = ":scrollbar-thumb"
	// Behaves is the Changed key of an element given another behaviour.
	Behaves = "behaves"
)

// Pipeline is what the stages keep per node. css writes Style and clears
// DirtyStyle, DirtyTree, DirtyState and DirtyStyleText; layout clears DirtyLayout and
// DirtyDescendant.
type Pipeline struct {
	// Changed names what changed with DirtyTree, until css next runs:
	// ".class", "#id" and "[attribute" for the element's own, and Children
	// for its children added or removed.
	Changed []string
	// FirstMoved is, while Changed holds Children, the place among the
	// node's children of the first one added or removed since: those
	// before it kept theirs.
	FirstMoved int
	Dirty      Dirty
	// listed is set while the parent lists the node as marked (marked.go).
	listed bool
	// holds is set once the Document listed the node, or one below it (Hold).
	holds bool
	// undrawn is set on an element that is never drawn, whatever its style (Undrawn).
	undrawn bool
	// tied is set on a field with a form given (SetFormOf), on that form, and on all above either.
	tied bool
	// numbers is set once the node numbers something, or one below it does (Number).
	numbers bool
	// childrenStyled counts the times css restyled the node's children for one added or
	// removed.
	childrenStyled uint16
	// left is where an element was styled, once it is taken out from there.
	left *place
	// StyledState is the node's state when css last styled it.
	StyledState State
	// Style is the node's computed style; a text node's is its parent's.
	Style *computed.Computed
	// Shown is what paint draws: Style itself, or a copy with running
	// transitions' values while any run; a text node's is its parent's.
	Shown *computed.Computed
	// Placed is the node's principal box after layout, which BorderBoxOf
	// asks for its border box in the document's space.
	Placed interface{ Rect() geom.Rect }
	// Before and After are the nodes of the element's ::before and ::after
	// boxes (NewGenerated), nil while the pseudo-element generates none.
	// css keeps them; export never writes them.
	Before, After *Node
	// ref is the program's own value (RefOf). It is here and not in the rare part, as a page
	// that scripts make has one on nearly every node.
	ref any
	// rare is what few nodes keep, nil until there is something to keep.
	rare *rare
}

// place is where an element was styled: under parent, the times its children had been
// restyled when the element left it.
type place struct {
	parent *Node
	styled uint16
}

// leaves notes that n, styled under parent, is taken out from there.
func (n *Node) leaves(parent *Node) {
	if n.IsText() || n.pipe.Style == nil || n.pipe.left != nil {
		return
	}
	n.pipe.left = &place{parent: parent, styled: parent.pipe.childrenStyled}
}

// enters flags n, just put under parent, as moved, unless it is back under the parent it
// was styled under before css saw it gone: nothing above it changed that css was not told.
func (n *Node) enters(parent *Node) {
	left := n.pipe.left
	if left == nil {
		return
	}
	if left.parent == parent && left.styled == parent.pipe.childrenStyled {
		n.pipe.left = nil
		return
	}

	n.changed(Moved)
	n.mark(DirtyTree)
}

// Settle notes that css styled the node where it is, and its children, one added or
// removed, when children is set.
func (p *Pipeline) Settle(children bool) {
	p.left = nil
	if children {
		p.childrenStyled++
	}
}

// Data is the pipeline data of n.
func Data(n *Node) *Pipeline { return &n.pipe }
