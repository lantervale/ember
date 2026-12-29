package paint

import (
	"fmt"
	"math"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/cull"
)

// inked works t's boxes' Ink and Loose out unless they stand (Inked): after
// a layout that kept the others, those of the boxes it wrote alone.
func inked(t *box.Tree) {
	if t.Inked {
		return
	}
	kept := t.InkKept
	if kept {
		boundWritten(t.Root)
	} else {
		bound(t.Root)
	}
	t.Grouped = readsPage(t.Root)
	t.Inked, t.InkKept = true, true

	if kept && cull.Now() == cull.Check {
		checkInk(t)
	}
}

// readsPage reports whether something in the tree of root mixes with the page or filters it.
func readsPage(root *box.Box) bool { return root.Blends || root.Backdrops || root.TopReads }

// fewMoved is how many boxes Reink works out one by one. Each walks what
// holds it: past some, the whole page once costs less.
const fewMoved = 32

// Reink works the ink of moved out again, with that of the boxes under and
// above them, in a tree whose other boxes' ink stands: a frame in which one
// element of a long page moves walks that element's boxes, not the page. A
// tree none of whose ink stands is left to the next paint or hit test.
func Reink(t *box.Tree, moved []*box.Box) {
	if t == nil || t.Root == nil || !t.InkKept {
		return
	}
	if len(moved) > fewMoved {
		t.DropInk()
		return
	}
	inked(t)
	for _, b := range moved {
		reinkBox(b)
		if b.Parts == nil {
			continue
		}
		for _, part := range b.Parts.Boxes {
			reinkBox(part)
		}
	}
	t.Grouped = readsPage(t.Root)

	if cull.Now() == cull.Check {
		checkInk(t)
	}
}

// reinkBox works b's ink out again, with that of the boxes under and above it.
func reinkBox(b *box.Box) {
	bound(b)
	for a := b.Parent; a != nil; a = a.Parent {
		settle(a)
	}
}

// inkOfBox is what bound works out of a box.
type inkOfBox struct {
	ink                                     geom.Rect
	loose, group, canvas, blends, backdrops bool
	topReads                                bool
	rise, heldRise                          uint32
}

// checkInk reports the first box whose ink the whole walk works out
// otherwise than it stands.
func checkInk(t *box.Tree) {
	stood := map[*box.Box]inkOfBox{}
	eachBox(t.Root, func(b *box.Box) { stood[b] = inkNow(b) })
	bound(t.Root)

	var wrong *box.Box
	eachBox(t.Root, func(b *box.Box) {
		if wrong == nil && stood[b] != inkNow(b) {
			wrong = b
		}
	})
	if wrong != nil {
		cull.Differ(fmt.Sprintf("the ink of %s: %v, %v walking every box", named(wrong), stood[wrong], inkNow(wrong)))
	}
}

func inkNow(b *box.Box) inkOfBox {
	return inkOfBox{
		ink:       b.Ink,
		loose:     b.Loose,
		group:     b.Group,
		canvas:    b.Canvas,
		blends:    b.Blends,
		backdrops: b.Backdrops,
		topReads:  b.TopReads,
		rise:      b.Rise,
		heldRise:  b.HeldRise,
	}
}

func eachBox(b *box.Box, do func(b *box.Box)) {
	do(b)
	for _, c := range b.Children {
		eachBox(c, do)
	}
}

// bound sets the Ink and Loose of b and of the boxes under it, children
// first.
func bound(b *box.Box) {
	for _, c := range b.Children {
		bound(c)
	}
	settle(b)
}

// boundWritten is bound for the boxes under b, and b, a layout wrote since
// their ink was worked out.
func boundWritten(b *box.Box) {
	if b.Settled {
		return
	}
	for _, c := range b.Children {
		boundWritten(c)
	}
	settle(b)
}

// settle sets the Ink and Loose of b from those its children have: b's own
// ink, every rectangle paint culls a part of it by, and
// its children's where b's overflow doesn't cut them on both axes, in
// which case nothing under b shows outside it. A child of a box that
// scrolls without cutting counts where the scroll draws it. A box with a loose child
// is loose, so the walk reaches the child.
func settle(b *box.Box) {
	var blends, backdrops bool
	st := shown(b)
	b.HeldRise, b.TopReads = 0, false
	r, loose := ownInk(b, st), looseItself(b, st)
	cuts := st.Overflow.Width != computed.Visible && st.Overflow.Height != computed.Visible &&
		(b.Kind == box.Element || b.Kind == box.Viewport) && !paintsCells(st)
	drawsItself := func(n *dom.Node) bool { return dom.TagOf(n) == dom.Canvas || dom.TagOf(n) == dom.Iframe }
	canvas := b.Kind == box.Element && b.Node != nil && drawsItself(b.Node)
	// a clip widened by overflow-clip-margin shows its children up to it
	margin, widened := geom.Rect{}, false
	if cuts && st.ClipMargin != (computed.ClipMargin{}) {
		margin, widened = clipRect(b, geom.Vec2{})
	}
	for _, c := range b.Children {
		b.TopReads = b.TopReads || c.TopReads
		switch {
		case !c.Blends && !c.Backdrops:
		case c.Kind == box.Element && shown(c).InTopLayer():
			b.TopReads = true
		default:
			blends, backdrops = blends || c.Blends, backdrops || c.Backdrops
		}
		canvas = canvas || c.Canvas
		b.HeldRise = max(b.HeldRise, c.Rise)
		child := geom.Rect{X: c.Ink.X + c.Pos.X - b.Scroll.X, Y: c.Ink.Y + c.Pos.Y - b.Scroll.Y, W: c.Ink.W, H: c.Ink.H}
		switch {
		case c.Loose:
			loose = true
		case !cuts:
			r = union(r, child)
		case widened:
			r = union(r, intersect(child, margin))
		}
	}
	if b.Kind == box.Element && len(st.Filters) > 0 {
		r = filterInk(r, st.Filters, b.Size)
	}
	if s, ok := clipShapeOf(b, geom.Vec2{}, st); ok {
		r = intersect(r, s.bounds)
	}
	b.Ink, b.Loose, b.Canvas = r, loose, canvas
	b.Settled = true
	b.Rise = riseOf(b, st)
	settleGroup(b, st, blends, backdrops)
}

// settleGroup says whether b is the group that what it holds mixes in or filters the
// backdrop of, and whether b, or what it holds, does so in a group above b. blends and
// backdrops are what its children answer.
func settleGroup(b *box.Box, st *computed.Computed, blends, backdrops bool) {
	b.Group, b.Blends, b.Backdrops = false, blends, backdrops
	if b.Kind != box.Element {
		return
	}

	apart := keptApart(b, st)
	isolated := apart || isolates(b, st)
	root := apart || backdropRoot(st)
	b.Group = blends && isolated || backdrops && root
	b.Blends = blends && !isolated || !apart && st.BlendMode != computed.BlendNormal
	b.Backdrops = backdrops && !root || !apart && len(st.BackdropFilters) > 0
}

// riseOf is b's Rise, its HeldRise worked out. What a stacking context holds
// stacks inside it, unless a line-clamp hides the context itself.
func riseOf(b *box.Box, st *computed.Computed) uint32 {
	if b.Kind != box.Element {
		return b.HeldRise
	}

	how, z := placedAlone(b, st)
	hoisted := how == standsWhole || how == standsInPlace

	own := uint32(0)
	if hoisted && z >= 0 {
		own = riseAt(z)
	}
	if how == standsWhole && !b.Discarded {
		return own
	}

	return max(own, b.HeldRise)
}

// riseAt is the Rise of a box at z-index z, zero or more.
func riseAt(z int) uint32 {
	return uint32(min(z, math.MaxInt32)) + 1 //nolint:gosec // bounded: a z-index has 32 bits
}

// ownInk is what b itself draws and is hit at, in its own space: an
// element's or a marker's border box, fragments and shadows (inkOf) and
// its outline's ring, a text run's lines (textInk).
func ownInk(b *box.Box, st *computed.Computed) geom.Rect {
	e := entry{b: b}
	switch b.Kind {
	case box.Element, box.Marker:
		r := inkOf(e, st)
		if a := b.Area; a.W > 0 {
			r = union(r, a)
		}
		if outlined(b) {
			r = union(r, grow(r, outlineReach(st)))
		}
		return r
	case box.TextRun:
		if len(b.Lines) > 0 {
			return textInk(e, st)
		}
	case box.AnonymousBlock, box.Viewport, box.ControlPart:
	}
	return geom.Rect{}
}

// looseItself reports a box no Ink of its ancestors can hold: an
// absolutely or fixed positioned one, or one on the way to the block that
// placed it (Escapes), which the clips under that block don't cut
// (placedClip); a sticky one, which a scroll moves; a transformed one,
// drawn in a space the viewport doesn't cull in; one whose overflow cuts
// a single axis, whose content a scroll moves past it; and a select or a
// dialog, whose open list and modal layer paint finds wherever they lie.
func looseItself(b *box.Box, st *computed.Computed) bool {
	if b.Escapes || b.Style != nil && b.Style.Position == computed.Sticky {
		return true
	}
	if b.Kind != box.Element {
		return false
	}
	if st.Position == computed.Absolute || st.Position == computed.FixedPosition || st.Transformed() ||
		(st.Overflow.Width == computed.Visible) != (st.Overflow.Height == computed.Visible) {
		return true
	}
	if b.Node == nil {
		return false
	}
	does := dom.BehaviourOf(b.Node)

	return does == dom.Choice || does == dom.OpensModal
}

// inkSlack is how far a box's Ink is grown where it is tested: it is
// summed from the leaves up and its parts' places from the root down, and
// the two differ by the sums' rounding.
const inkSlack = 1

// sight is what the children of one box can show in or be hit at: the
// view their clip leaves, in the space they are painted in, or a scan's
// pixel there.
type sight struct {
	// whole walks every box.
	whole bool
	// probing tests pixel, none when the scan has no point.
	probing, pointless bool
	// pixel is what the scan's pixel spans there.
	pixel geom.Rect
	// view is what shows, when bounded.
	view    geom.Rect
	bounded bool
}

// sight is what shows through the clip c under the surface's transform
// now, as culled tests ink against it.
func (p *painter) sight(c *clip) sight {
	if p.whole {
		return sight{whole: true}
	}
	if p.probing {
		s := sight{probing: true, pointless: p.pointless}
		if !p.pointless {
			s.pixel = spanOf(pixelIn(p.s.Transform().Inverse(), p.point))
		}
		return s
	}
	view, bounded := p.view(c)
	return sight{view: view, bounded: bounded}
}

// spanOf is the least rect round corners.
func spanOf(corners [4]geom.Vec2) geom.Rect {
	left, right := spread(geom.V2(1, 0), corners[:])
	top, bottom := spread(geom.V2(0, 1), corners[:])

	return geom.Rect{X: left, Y: top, W: right - left, H: bottom - top}
}

// misses reports whether c, its border box's top-left at at, and all it
// holds are out of s: nothing of them would be drawn or hit.
func (s sight) misses(c *box.Box, at geom.Vec2) bool {
	if s.whole || c.Loose {
		return false
	}
	if s.probing && s.pointless {
		return true
	}
	r := grow(geom.Rect{X: at.X + c.Ink.X, Y: at.Y + c.Ink.Y, W: c.Ink.W, H: c.Ink.H}, inkSlack)
	if s.probing {
		return !overlaps(r, s.pixel)
	}
	return s.bounded && !shows(r, s.view)
}

// Inked works t's boxes' ink out unless it stands, as a paint does first:
// for a frame that draws chunks of t again without one.
func Inked(t *box.Tree) { inked(t) }
