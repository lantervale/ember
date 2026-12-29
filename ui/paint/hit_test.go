package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/stretchr/testify/assert"
)

func TestHitTestingFindsTheTopmostBoxInPaintOrder(t *testing.T) {
	under := el(0, 0, 50, 50, nil)
	over := el(0, 0, 50, 50, func(s *computed.Computed) { s.Position, s.ZIndex, s.ZAuto = computed.Relative, 1, false })
	flow := el(0, 0, 50, 50, nil)
	root := el(0, 0, 200, 200, nil, under, over, flow)
	tr := tree(root)
	assert.Same(t, over, HitTest(tr, geom.V2(10, 10)), "z 1 paints over the later flow box")
	assert.Same(t, root, HitTest(tr, geom.V2(100, 100)), "transparent boxes still take the pointer")
	assert.Nil(t, HitTest(tr, geom.V2(300, 10)))
}

func TestHitTestingSkipsTextRunsAndHiddenBoxes(t *testing.T) {
	p := el(0, 0, 100, 20, nil)
	p.Append(text(0, 0, "hello", p.Style))
	gone := el(0, 0, 100, 20, func(s *computed.Computed) { s.Visible = false })
	root := el(0, 0, 200, 200, nil, p, gone)
	assert.Same(t, p, HitTest(tree(root), geom.V2(5, 5)), "the text's element, never its run, nor a hidden box")
}

func TestHitTestingPassesThroughPointerEventsNone(t *testing.T) {
	under := el(0, 0, 100, 100, nil)
	back := el(0, 0, 20, 20, nil)
	over := el(0, 0, 100, 100, func(s *computed.Computed) {
		s.Position, s.ZIndex, s.ZAuto, s.PointerNone = computed.Relative, 1, false, true
	}, back)
	root := el(0, 0, 200, 200, nil, under, over)
	tr := tree(root)
	assert.Same(t, under, HitTest(tr, geom.V2(50, 50)), "what is under a pointer-events: none box takes the pointer")
	assert.Same(t, back, HitTest(tr, geom.V2(10, 10)), "a child with auto takes it back")
}

func TestHitTestingHonoursClipsScrollAndTransforms(t *testing.T) {
	item := el(0, 0, 100, 300, nil)
	sc := el(0, 0, 100, 100, func(s *computed.Computed) {
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}, item)
	sc.Scroll = geom.V2(0, 50)
	turned := el(200, 0, 40, 20, func(s *computed.Computed) {
		s.Transform = []computed.TransformOp{{Kind: computed.Rotate, A: [6]float32{geom.Pi / 2}}}
	})
	root := el(0, 0, 400, 400, nil, sc, turned)
	tr := tree(root)
	assert.Same(t, item, HitTest(tr, geom.V2(50, 90)))
	assert.Same(t, root, HitTest(tr, geom.V2(50, 150)), "clipped away below the scroller")
	assert.Same(t, turned, HitTest(tr, geom.V2(220, 25)), "turned upright about its centre")
	assert.Same(t, root, HitTest(tr, geom.V2(201, 2)), "its old corner is empty now")
}

func TestHitTestingAZeroOpacityBoxStillTakesThePointer(t *testing.T) {
	ghost := el(0, 0, 50, 50, func(s *computed.Computed) { s.Opacity = 0 })
	root := el(0, 0, 100, 100, nil, ghost)
	assert.Same(t, ghost, HitTest(&box.Tree{Root: root}, geom.V2(5, 5)), "as in CSS: opacity 0 is still there")
}

func TestAHitTestReadsTheShownStyleOfRowsOutOfView(t *testing.T) {
	var rows []*box.Box
	for i := range 40 {
		rows = append(rows, el(0, float32(i)*20, 100, 20, bg(red)))
	}
	moved := rows[35]
	moved.Node = dom.NewElement(dom.Div)
	st := moved.Style.Clone()
	st.Transform = []computed.TransformOp{{Kind: computed.Translate, X: computed.Px(0), Y: computed.Px(-700)}}
	dom.Data(moved.Node).Shown = st
	list := el(0, 0, 100, 100, func(s *computed.Computed) {
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}, rows...)
	assert.Same(t, moved, HitTest(tree(el(0, 0, 400, 300, nil, list)), geom.V2(50, 10)),
		"the row a transform set at run time brought into view, though its layout style has none")
}

func TestHitTestingTakesABoxsRightAndBottomEdgesAsOutsideAsChromeDoes(t *testing.T) {
	cell := el(100, 10, 40, 40, nil)
	below := el(100, 50, 40, 40, nil)
	root := el(0, 0, 200, 200, nil, cell, below)
	tr := tree(root)
	assert.Same(t, cell, HitTest(tr, geom.V2(100, 10)), "its top-left corner is in")
	assert.Same(t, below, HitTest(tr, geom.V2(120, 50)), "its bottom edge is the next box's top")
	assert.Same(t, root, HitTest(tr, geom.V2(140, 30)), "its right edge is out")
	clipped := el(0, 0, 100, 100, nil)
	sc := el(0, 0, 50, 50, func(s *computed.Computed) {
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}, clipped)
	outer := el(0, 0, 200, 200, nil, sc)
	assert.Same(t, outer, HitTest(tree(outer), geom.V2(50, 20)), "a clip's right edge is out too")
	assert.Same(t, clipped, HitTest(tree(outer), geom.V2(49, 20)))
}

func TestAPointHitsThroughATransformByItsPixelSquare(t *testing.T) {
	r := geom.Rect{X: 0, Y: 0, W: 40, H: 20}
	turned := geom.Transform2DFrom(geom.Vec2{}, geom.Pi/6, 0, geom.V2(1, 1))
	back := turned.Inverse()
	inside := turned.Xform(geom.V2(20, 10))
	assert.True(t, reaches(r, back, inside), "a point inside")
	before := turned.Xform(geom.V2(-0.5, 10))
	assert.True(t, reaches(r, back, before), "half a pixel before the left edge, the square reaches in")
	assert.False(t, reaches(r, back, turned.Xform(geom.V2(43, 10))), "three pixels past the right edge")
}

func TestAPointHitsABoxThatItsPixelReaches(t *testing.T) {
	between := el(20.5, 0, 30, 40, nil)
	empty := el(80, 0, 0, 40, nil)
	root := el(0, 0, 200, 200, nil, between, empty)
	tr := tree(root)

	assert.Same(t, root, HitTest(tr, geom.V2(19.5, 10)), "a whole pixel before it")
	assert.Same(t, between, HitTest(tr, geom.V2(19.75, 10)), "three quarters of one")
	assert.Same(t, between, HitTest(tr, geom.V2(20, 10)), "the pixel it starts in")
	assert.Same(t, between, HitTest(tr, geom.V2(50.25, 10)))
	assert.Same(t, root, HitTest(tr, geom.V2(50.5, 10)), "its right edge is out")
	assert.Same(t, root, HitTest(tr, geom.V2(79.5, 10)), "an empty box is never hit")
}

func TestAPixelIsAsLargeAsWhatItCoversInAShrunkenBox(t *testing.T) {
	shrink := func(s *computed.Computed) {
		s.Transform = []computed.TransformOp{{Kind: computed.ScaleOp, A: [6]float32{0.1, 0.1}}}
	}
	cuts := func(s *computed.Computed) {
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}
	leaf := el(5, 5, 100, 100, nil)
	inner := el(6, 0, 100, 100, cuts, leaf)
	page := el(0, 0, 1000, 1000, shrink, inner)
	root := el(0, 0, 1000, 1000, nil, page)
	tr := tree(root)

	// about the page's centre, inner stands from 450.6 to 460.6, and leaf from 451.1
	at := geom.V2(450.25, 455)
	assert.Same(t, leaf, HitTest(tr, at), "the pixel covers ten of the page's")
	whole, _ := hitTest(tr, at, nil, true)
	assert.Same(t, leaf, whole, "walking every box")
}

func TestATablesClipLeavesItsCaptionsOut(t *testing.T) {
	caption := el(0, 0, 100, 10, func(s *computed.Computed) { s.TablePart = computed.TableCaption })
	above := el(0, 10, 100, 40, nil)
	table := el(0, 0, 100, 60, func(s *computed.Computed) {
		s.Table = true
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}, caption, above)
	table.Wrap = box.Edges{Top: 20}
	root := el(0, 0, 200, 200, nil, table)
	assert.Same(t, caption, HitTest(tree(root), geom.V2(50, 5)), "the caption stands outside the table's clip")
	assert.Same(t, root, HitTest(tree(root), geom.V2(50, 15)), "what overflows the grid into the caption's room is cut")
	assert.Same(t, above, HitTest(tree(root), geom.V2(50, 25)))
}
