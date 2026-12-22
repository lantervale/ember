package paint //nolint:testpackage // white-box: builds box trees by hand and reads the live set's chunks

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// stuck is a sticky header box of 380 by 20 at the top of a page, with
// a node, as a page's sticky header is.
func stuck(children ...*box.Box) *box.Box {
	b := el(0, 0, 380, 20, func(s *computed.Computed) {
		s.Position, s.Inset.Top, s.Background = computed.Sticky, computed.Px(0), blue
	}, children...)
	b.Node = dom.NewElement(dom.Div)
	return b
}

// pageWith is rowedPage with b first in its body.
func pageWith(b *box.Box) *box.Tree {
	tr := rowedPage()
	body := tr.Root.Children[0].Children[0]
	body.Children = append([]*box.Box{b}, body.Children...)
	b.Parent = body
	return tr
}

func TestAStickyHeaderIsAChunkKeptByReferenceAndPlacedByItsMove(t *testing.T) {
	header := stuck()
	tr := pageWith(header)
	c, list := onCanvas(t)
	var set LiveSet
	frame := Frame{Live: &set}
	from := c.Mark()
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))

	require.True(t, set.Kept())
	require.Len(t, set.Gaps(), 1, "the header")
	var r twod.Recording
	require.True(t, c.KeepAround(from, set.Gaps(), &r))
	set.Keep(c)
	assert.True(t, set.PlacesAll([]*box.Box{header}), "kept by reference")
	assert.False(t, set.PlacesAll([]*box.Box{tr.Root.Children[0]}), "the root is no chunk")

	header.Pos.Y += 50
	c.Truncate(from)
	viewport := geom.Rect{W: 400, H: 300}
	require.True(t, c.ReplayAround(&r, func(i int) { FillGap(c, &set, i, 0, PlacedIn(viewport)) }))
	refs := list().Refs
	require.Len(t, refs, 3, "the page before it, the header, the page after it")
	assert.Equal(t, geom.V2(0, 50), refs[1].Placement.Offset, "placed by the header's move since the paint")
	assert.Equal(t, viewport, refs[1].Placement.Clip)
	assert.True(t, refs[1].Placement.Clipped)
	assert.Empty(t, list().Vertices, "nothing painted")
}

func TestAStickyBoxHoldingARaisedContextIsOneChunk(t *testing.T) {
	raised := el(10, 0, 30, 10, func(s *computed.Computed) {
		s.Position, s.ZAuto, s.ZIndex, s.Background = computed.Relative, false, 1, red
	})
	tr := pageWith(stuck(raised))
	c, _ := onCanvas(t)
	var set LiveSet
	frame := Frame{Live: &set}
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))

	assert.Len(t, set.Gaps(), 1, "a sticky box starts a stacking context: the raised box is drawn in it, nothing hoisted")
}

func TestAFixedBoxIsAChunkKeptByReference(t *testing.T) {
	fixed := el(0, 0, 40, 40, func(s *computed.Computed) {
		s.Position, s.Inset.Top, s.Inset.Left, s.Background = computed.FixedPosition, computed.Px(10), computed.Px(10), red
	})
	fixed.Node = dom.NewElement(dom.Div)
	tr := pageWith(fixed)
	c, _ := onCanvas(t)
	var set LiveSet
	frame := Frame{Live: &set}
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))

	require.Len(t, set.Gaps(), 1)
	set.Keep(c)
	assert.True(t, set.PlacesAll([]*box.Box{fixed}))
}

func TestAStickyBoxMovedByAFractionalScrollIsDrawnOnThePixelTheScrollIs(t *testing.T) {
	header := stuck()
	tr := pageWith(header)
	tr.Root.Scroll = geom.V2(0, 37.3)
	header.Pos.Y, header.Sticky = 37.3, geom.V2(0, 37.3)

	assert.Equal(t, geom.V2(0, 37), ScrollOf(tr.Root, 1), "the scroll is drawn at 37")
	assert.Equal(t, geom.V2(10, 10), At(header, 1), "and so is the header's move: it stays at the top of the body")

	inner := el(0, 100, 380, 60, func(s *computed.Computed) { s.Overflow.Height = computed.Scroll })
	nested := stuck()
	inner.Append(nested)
	tr.Root.Children[0].Children[0].Append(inner)
	inner.Scroll = geom.V2(0, 10.5)
	nested.Pos.Y, nested.Sticky = 10.5, geom.V2(0, 10.5)
	assert.Equal(t, geom.V2(10, 73), At(nested, 1),
		"a box stuck in a scroller of the page moves by that scroll, unsnapped")
}

func TestAKeptChunkPlacedWithNoClipIsDrawnAsItWas(t *testing.T) {
	header := stuck()
	tr := pageWith(header)
	c, list := onCanvas(t)
	var set LiveSet
	frame := Frame{Live: &set}
	from := c.Mark()
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))
	var r twod.Recording
	require.True(t, c.KeepAround(from, set.Gaps(), &r))
	set.Keep(c)

	c.Truncate(from)
	require.True(t, c.ReplayAround(&r, func(i int) { FillGap(c, &set, i, 0, Placed()) }))

	refs := list().Refs
	require.Len(t, refs, 3)
	assert.Equal(t, twod.Placing{}, twod.Placing(refs[1].Placement), "where it was, under no clip of the placing")
}

func TestALivePartOfAPlacedFrameIsDrawnWhereItsBoxIsNow(t *testing.T) {
	bar := ctl(dom.Progress, 200, 10)
	bar.Pos = geom.V2(0, 500)
	tr := pageWith(bar)
	c, list := onCanvas(t)
	var set LiveSet
	frame := Frame{Live: &set, Ahead: geom.V2(0, 300), Time: 0.2}
	from := c.Mark()
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))
	require.Len(t, set.Gaps(), 2, "the slide and the viewport's bars")
	var r twod.Recording
	require.True(t, c.KeepAround(from, set.Gaps(), &r))
	set.Keep(c)
	was := At(bar, 1)

	tr.Root.Scroll = geom.V2(0, 400)
	c.Truncate(from)
	viewport := geom.Rect{W: 400, H: 300}
	require.True(t, c.ReplayAround(&r, func(i int) { FillGap(c, &set, i, 0.2, PlacedIn(viewport)) }))

	now := At(bar, 1)
	assert.Equal(t, was.Sub(geom.V2(0, 400)), now, "the bar moved up by the scroll")
	drawn := list().Vertices
	require.NotEmpty(t, drawn, "the slide is drawn again")
	for _, v := range drawn {
		if v.Pos.Y < now.Y-1 || v.Pos.Y > now.Y+11 {
			if v.Pos.X > 380 {
				continue // the viewport's scrollbar
			}
			t.Fatalf("a vertex at %v, the bar at %v: drawn where the frame was built, not where the bar is", v.Pos, now)
		}
	}
}

func TestAtSnapsABoxUnderAFixedOneAsItsParentIs(t *testing.T) {
	fixed := el(0, 0, 40, 40, func(s *computed.Computed) { s.Position = computed.FixedPosition })
	fixed.Node = dom.NewElement(dom.Div)
	inner := el(5, 5, 10, 10, nil)
	fixed.Append(inner)
	tr := pageWith(fixed)
	tr.Root.Scroll = geom.V2(0, 37.3)
	fixed.Pos.Y, fixed.Sticky = 37.3, geom.V2(0, 37.3)

	assert.Equal(t, At(fixed, 1).Add(geom.V2(5, 5)), At(inner, 1), "the inner box lands where its snapped parent puts it")
}

// sliding is a stacking context of its own with a translateX transform
// of dx, holding a red block, which a test moves by its transform.
func sliding(dx float32) *box.Box {
	b := el(20, 20, 100, 40, func(s *computed.Computed) {
		s.Transform = []computed.TransformOp{{Kind: computed.Translate, X: computed.Px(dx), Y: computed.Px(0)}}
		s.Background = blue
	}, el(5, 5, 20, 20, bg(red)))
	b.Node = dom.NewElement(dom.Div)
	return b
}

func translatingFrame(mover *box.Box, set *LiveSet) Frame {
	return Frame{
		Live:        set,
		Moving:      func(n *dom.Node) bool { return n == mover.Node },
		Translating: func(n *dom.Node) bool { return n == mover.Node },
	}
}

func TestAContextMovingByItsTransformAloneIsPlacedByItsTranslation(t *testing.T) {
	mover := sliding(10)
	tr := pageWith(mover)
	c, list := onCanvas(t)
	var set LiveSet
	frame := translatingFrame(mover, &set)
	from := c.Mark()
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))
	require.Len(t, set.Gaps(), 1, "the moving context")
	var r twod.Recording
	require.True(t, c.KeepAround(from, set.Gaps(), &r))
	set.Keep(c)

	mover.Style.Transform[0].X = computed.Px(40)
	c.Truncate(from)
	require.True(t, c.ReplayAround(&r, func(i int) { FillGap(c, &set, i, 0, Placed()) }))

	refs := list().Refs
	require.Len(t, refs, 3, "the page before it, the context, the page after it")
	assert.Equal(t, geom.V2(30, 0), refs[1].Placement.Offset, "placed by the translation's change")
	assert.Empty(t, list().Vertices, "nothing drawn")
	assert.True(t, set.Placed())
	assert.False(t, set.GlyphsOffGrid(), "a whole-pixel translation of a box without text")
}

func TestAContextWhoseTransformTurnedIsDrawnAgainWhole(t *testing.T) {
	mover := sliding(10)
	tr := pageWith(mover)
	c, list := onCanvas(t)
	var set LiveSet
	frame := translatingFrame(mover, &set)
	from := c.Mark()
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))
	var r twod.Recording
	require.True(t, c.KeepAround(from, set.Gaps(), &r))
	set.Keep(c)

	mover.Style.Transform = append(mover.Style.Transform, computed.TransformOp{Kind: computed.Rotate, A: [6]float32{30}})
	c.Truncate(from)
	require.True(t, c.ReplayAround(&r, func(i int) { FillGap(c, &set, i, 0, Placed()) }))

	assert.Len(t, list().Refs, 2, "the page round it")
	assert.NotEmpty(t, list().Vertices, "the context drawn again whole, turned")
	assert.False(t, set.Placed())
}

func TestAContextMovingByMoreThanItsTransformIsDrawnAgainWhole(t *testing.T) {
	mover := sliding(10)
	tr := pageWith(mover)
	c, list := onCanvas(t)
	var set LiveSet
	frame := Frame{Live: &set, Moving: func(n *dom.Node) bool { return n == mover.Node }}
	from := c.Mark()
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))
	var r twod.Recording
	require.True(t, c.KeepAround(from, set.Gaps(), &r))
	set.Keep(c)

	mover.Style.Transform[0].X = computed.Px(40)
	c.Truncate(from)
	require.True(t, c.ReplayAround(&r, func(i int) { FillGap(c, &set, i, 0, Placed()) }))

	assert.NotEmpty(t, list().Vertices, "its colour may move too: drawn again whole")
}

func TestAChunkTreeNamesTheBoxesOfItsChunks(t *testing.T) {
	header := stuck()
	tr := pageWith(header)
	c, _ := onCanvas(t)
	var set LiveSet
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Live(&set))

	var boxes []*box.Box
	set.Chunks(func(b *box.Box, moving bool) {
		assert.False(t, moving)
		boxes = append(boxes, b)
	})

	assert.Equal(t, []*box.Box{header}, boxes, "the sticky header, not the page")
}

// raised is a stacking context of its own at (20, y), 100 by 40, holding a
// red block.
func raised(y float32) *box.Box {
	b := el(20, y, 100, 40, func(s *computed.Computed) {
		s.Position, s.ZAuto, s.ZIndex = computed.Relative, false, 0
		s.Background = blue
	}, el(5, 5, 20, 20, bg(red)))
	b.Node = dom.NewElement(dom.Div)
	return b
}

// composedPage paints a page of two raised contexts on a canvas, composed,
// and keeps the frame round them: the first context, the canvas, its list,
// the tree and the frame's recording.
func composedPage(t *testing.T) (*box.Box, *twod.Canvas, func() *draw.List, *LiveSet, *twod.Recording) {
	t.Helper()
	return composedPageOf(t, raised(20), raised(100))
}

// composedPageOf is composedPage for the contexts a and b.
func composedPageOf(
	t *testing.T,
	a, b *box.Box,
) (*box.Box, *twod.Canvas, func() *draw.List, *LiveSet, *twod.Recording) {
	t.Helper()
	tr := tree(el(0, 0, 400, 300, nil, a, b))
	c, list := onCanvas(t)
	set := &LiveSet{}
	frame := Frame{Live: set, Composed: true}
	from := c.Mark()
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))
	require.Len(t, set.Gaps(), 2, "each context a chunk")
	r := &twod.Recording{}
	require.True(t, c.KeepAround(from, set.Gaps(), r))
	set.Keep(c)
	c.Truncate(from)

	return a, c, list, set, r
}

func TestAComposedPaintKeepsEveryStackingContextByReference(t *testing.T) {
	_, c, list, set, r := composedPage(t)

	require.True(t, c.ReplayAround(r, func(i int) { FillGap(c, set, i, 0, Placed()) }))

	assert.Empty(t, list().Vertices, "nothing drawn: the page and both contexts by reference")
	assert.Len(t, list().Refs, 5, "the page before, a, between, b, after")
	blink, move := set.NeedsFrames()
	assert.False(t, blink)
	assert.False(t, move, "a still context asks for no frame")
}

func TestAChunkOwningAChangeIsDrawnAgainInItsGapAndKept(t *testing.T) {
	a, c, list, set, r := composedPage(t)
	inner := a.Children[0]

	require.True(t, set.Rebuild([]*box.Box{inner}), "the block lies in a's context")
	inner.Style.Background = blue
	require.True(t, c.ReplayAround(r, func(i int) { FillGap(c, set, i, 0, Placed()) }))

	drawn := len(list().Vertices)
	assert.Equal(t, 8, drawn, "a drawn again whole: its box and the block, two quads")
	assert.Len(t, list().Refs, 4, "the page before, between, b, after")
	for _, v := range list().Vertices {
		assert.Equal(t, blue, v.Color, "drawn as the block is now")
	}

	before := len(list().Vertices)
	require.True(t, set.Rebuild(nil))
	require.True(t, c.ReplayAround(r, func(i int) { FillGap(c, set, i, 0, Placed()) }))
	assert.Len(t, list().Vertices, before, "the next frame draws the fresh a by reference")
	assert.Len(t, list().Refs, 4+5)
}

// treeRoom is how many nodes set holds and the memory their recordings
// hold.
func treeRoom(set *LiveSet) (int, int) {
	room := 0
	for i := range set.nodes {
		room += set.nodes[i].rec.Room()
	}
	return len(set.nodes), room
}

func TestAChunkRebuiltEveryFrameGrowsNeitherTheTreeNorItsRoom(t *testing.T) {
	// a holds two pseudo stacking contexts, a relative block and a float,
	// which the paint watches and folds: no chunk, no kid of the tree
	a := raised(20)
	a.Append(
		el(30, 5, 20, 20, func(s *computed.Computed) { s.Position, s.Background = computed.Relative, red }),
		el(60, 5, 20, 20, func(s *computed.Computed) { s.Float, s.Background = computed.FloatLeft, red }),
	)
	_, c, _, set, r := composedPageOf(t, a, raised(100))
	inner := a.Children[0]
	rebuild := func() {
		require.True(t, set.Rebuild([]*box.Box{inner}))
		require.True(t, c.ReplayAround(r, func(i int) { FillGap(c, set, i, 0, Placed()) }))
	}
	for range 3 {
		rebuild()
	}
	nodes, room := treeRoom(set)

	for range 300 {
		rebuild()
	}

	after, roomAfter := treeRoom(set)
	assert.Equal(t, nodes, after, "the fresh chunk takes the slot of the one it replaces, its kids the old kids'")
	assert.Equal(t, room, roomAfter, "and their recordings' room")
	assert.True(t, c.ReplayAround(r, func(i int) { FillGap(c, set, i, 0, Placed()) }), "still replayed by reference")
}

func TestABoxOutsideEveryChunkCannotBeRebuilt(t *testing.T) {
	a, _, _, set, _ := composedPage(t)
	page := a.Parent

	assert.False(t, set.Rebuild([]*box.Box{page}), "the page itself is no chunk")
	assert.True(t, set.Rebuild([]*box.Box{a}), "a context owns itself")
}

func TestAnUncomposedPaintFoldsStillContextsAsBefore(t *testing.T) {
	a, b := raised(20), raised(100)
	c, _ := onCanvas(t)
	var set LiveSet
	Paint(c, tree(el(0, 0, 400, 300, nil, a, b)), Viewport(geom.Rect{W: 400, H: 300}), Live(&set))

	assert.Empty(t, set.Gaps())
}

// block is a blue block of the page's flow at y, 300 by 100, holding a red
// one 20 down.
func block(y float32) *box.Box {
	b := el(20, y, 300, 100, bg(blue), el(10, 20, 20, 20, bg(red)))
	b.Node = dom.NewElement(dom.Div)
	return b
}

// slabbedPage paints a page of ten blocks of its flow, two screens tall, on
// a canvas, composed, and keeps the frame round its slabs: the blocks, the
// canvas, its list, the tree and the frame's recording.
func slabbedPage(t *testing.T) ([]*box.Box, *twod.Canvas, func() *draw.List, *LiveSet, *twod.Recording) {
	t.Helper()
	blocks := make([]*box.Box, 0, 10)
	for i := range 10 {
		blocks = append(blocks, block(float32(i)*200))
	}
	tr := tree(el(0, 0, 400, 2000, nil, blocks...))
	c, list := onCanvas(t)
	set := &LiveSet{}
	frame := Frame{Live: set, Composed: true}
	from := c.Mark()
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 2000}), Each(&frame))
	require.Len(t, set.Gaps(), 8, "a slab for each band of 256 the blocks' tops fall in")
	r := &twod.Recording{}
	require.True(t, c.KeepAround(from, set.Gaps(), r))
	set.Keep(c)
	c.Truncate(from)

	return blocks, c, list, set, r
}

func TestALongFlowIsCutIntoSlabsKeptByReference(t *testing.T) {
	_, c, list, set, r := slabbedPage(t)

	require.True(t, c.ReplayAround(r, func(i int) { FillGap(c, set, i, 0, Placed()) }))

	assert.Empty(t, list().Vertices, "nothing drawn: every slab by reference")
	assert.Len(t, list().Refs, 8+9, "the eight slabs and the page's parts round them")
	blink, move := set.NeedsFrames()
	assert.False(t, blink)
	assert.False(t, move, "a slab asks for no frame")
}

func TestAChangeInAFlowDrawsAgainTheSlabsItLiesInAlone(t *testing.T) {
	blocks, c, list, set, r := slabbedPage(t)
	inner := blocks[3].Children[0]

	require.True(t, set.Rebuild([]*box.Box{inner}), "the block lies in the page's flow, in a slab")
	inner.Style.Background = blue
	require.True(t, c.ReplayAround(r, func(i int) { FillGap(c, set, i, 0, Placed()) }))

	assert.Equal(t, 8, len(list().Vertices), "the slab of band 2 drawn again: the block at 600 and its red one")
	assert.Len(t, list().Refs, 7+9, "the other seven slabs by reference, and the page's parts")
	for _, v := range list().Vertices {
		assert.Equal(t, blue, v.Color, "drawn as the block is now")
	}

	before := len(list().Vertices)
	require.True(t, set.Rebuild(nil))
	require.True(t, c.ReplayAround(r, func(i int) { FillGap(c, set, i, 0, Placed()) }))
	assert.Len(t, list().Vertices, before, "the next frame draws the fresh slab by reference")
	assert.Len(t, list().Refs, 7+9+8+9)
}

func TestABlockReachingOverTwoBandsDrawsAgainBothSlabs(t *testing.T) {
	blocks, c, list, set, r := slabbedPage(t)
	tall := blocks[1]
	tall.Size.Y = 300
	tall.Ink.H = 300

	require.True(t, set.Rebuild([]*box.Box{tall}), "the block lies in the page's flow")
	require.True(t, c.ReplayAround(r, func(i int) { FillGap(c, set, i, 0, Placed()) }))

	assert.Equal(t, 3*8, len(list().Vertices), "bands 0 and 1 drawn again: the blocks at 0, 200 and 400, each two quads")
	assert.Len(t, list().Refs, 6+9, "the other six slabs by reference, and the page's parts")
}

func TestABoxOfAFlowNoSlabHoldsIsNoRebuild(t *testing.T) {
	blocks, _, _, set, _ := slabbedPage(t)
	page := blocks[0].Parent

	assert.False(t, set.Rebuild([]*box.Box{page}), "the page itself is no chunk")
	loose := blocks[2]
	loose.Loose = true
	assert.False(t, set.Rebuild([]*box.Box{loose}), "a loose box's drawing lies anywhere")
}
