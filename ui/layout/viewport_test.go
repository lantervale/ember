package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// scrollingRoot is a root in a viewport that scrolls: overflow auto with
// a bar gutter points wide, scrolled down by scroll.
func scrollingRoot(gutter, scroll float32, children ...*dom.Node) *dom.Node {
	port := computed.Initial()
	port.Display = computed.Block
	port.Overflow = computed.Size[computed.Overflow]{Width: computed.OverflowAuto, Height: computed.OverflowAuto}
	port.ScrollbarWidth, port.ScrollbarHeight = gutter, gutter
	root := el(dom.HTML, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Viewport = port
	}, children...)
	dom.Data(root).SetScroll(geom.V2(0, scroll))
	return root
}

func fixedAt(top, h float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Position = computed.FixedPosition
		st.Inset.Top, st.Inset.Left = computed.Px(top), computed.Px(0)
		st.Size.Width = computed.Px(50)
		st.Size.Height = computed.Px(h)
	}
}

func TestAScrollingViewportHoldsTheRootAtItsOwnHeight(t *testing.T) {
	tall := blockOf(2000, nil)
	root := scrollingRoot(0, 0, tall)
	tr := lay(root, 400)
	v := tr.Root
	require.Equal(t, box.Viewport, v.Kind)
	assert.Same(t, root, v.Node, "the root keeps the viewport's scroll offset")
	assert.Equal(t, geom.V2(400, 600), v.Size)
	assert.Equal(t, geom.V2(400, 2000), v.Content)
	assert.Same(t, v, tr.Of[root].Parent)
	assert.Equal(t, geom.V2(400, 2000), tr.Of[root].Size, "html is as tall as the page, not the viewport")
}

func TestWithoutAScrollingViewportTheRootIsTheTreesRoot(t *testing.T) {
	root := el(dom.HTML, block, blockOf(2000, nil))
	tr := lay(root, 400)
	assert.Same(t, tr.Of[root], tr.Root)
	assert.Nil(t, tr.Root.Parent)
}

func TestAScrolledViewportMovesThePage(t *testing.T) {
	tall := blockOf(2000, nil)
	root := scrollingRoot(0, 300, tall)
	tr := lay(root, 400)
	assert.Equal(t, geom.V2(0, 300), tr.Root.Scroll)
	assert.Equal(t, geom.Rect{Y: -300, W: 400, H: 2000}, tr.Of[tall].Rect())
	assert.Equal(t, geom.Vec2{}, tr.Of[root].Scroll, "the offset is the viewport's, not html's")

	dom.Data(root).SetScroll(geom.V2(0, 99999))
	assert.True(t, movedIn(tr, root))
	assert.Equal(t, geom.V2(0, 1400), tr.Root.Scroll, "clamped to the page's end")
	assert.Equal(t, geom.V2(0, 1400), dom.Data(root).Scroll())
}

func TestPercentHeightsResolveAgainstTheViewport(t *testing.T) {
	full := func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Height = computed.Percent(100)
	}
	body := el(dom.Body, full, blockOf(1600, nil))
	root := scrollingRoot(0, 0, body)
	full(dom.Data(root).Style)
	tr := lay(root, 400)
	assert.Equal(t, float32(600), tr.Of[root].Size.Y)
	assert.Equal(t, float32(600), tr.Of[body].Size.Y)
	assert.Equal(t, float32(1600), tr.Root.Content.Y, "what overflows html still scrolls")
}

func TestAnAutoViewportMakesRoomForItsBarOnceThePageOverflows(t *testing.T) {
	page := blockOf(2000, nil)
	tr := lay(scrollingRoot(15, 0, page), 400)
	assert.Equal(t, geom.V2(15, 0), tr.Root.Scrollbar)
	assert.Equal(t, float32(385), tr.Of[page].Size.X)

	short := blockOf(100, nil)
	tr = lay(scrollingRoot(15, 0, short), 400)
	assert.Equal(t, geom.Vec2{}, tr.Root.Scrollbar)
	assert.Equal(t, float32(400), tr.Of[short].Size.X)
}

func TestARetainedViewportDropsItsBarOnceThePageFits(t *testing.T) {
	page := blockOf(2000, nil)
	root := scrollingRoot(15, 0, page)
	var kept Retained
	tr := Layout(root, geom.V2(400, 600), ahemFonts{}, Retain(&kept))
	require.Equal(t, float32(385), tr.Of[page].Size.X)
	first := tr.Root

	st := dom.Data(page).Style.Clone()
	st.Size.Height = computed.Px(100)
	dom.Data(page).Style = st
	dom.Data(page).Dirty |= dom.DirtyLayout
	dom.Data(root).Dirty |= dom.DirtyDescendant
	tr = Layout(root, geom.V2(400, 600), ahemFonts{}, Retain(&kept))
	assert.Equal(t, float32(400), tr.Of[page].Size.X)
	assert.Equal(t, geom.Vec2{}, tr.Root.Scrollbar)
	assert.Same(t, first, tr.Root, "the viewport's box is kept")
}

func TestAFixedBoxStaysPutInAScrolledViewport(t *testing.T) {
	inner := el(dom.Div, fixedAt(5, 10))
	bar := el(dom.Div, fixedAt(20, 30), inner)
	root := scrollingRoot(0, 300, blockOf(100, nil), bar, blockOf(2000, nil))
	tr := lay(root, 400)
	assert.Equal(t, geom.Rect{Y: 20, W: 50, H: 30}, tr.Of[bar].Rect())
	assert.Equal(t, geom.Rect{Y: 5, W: 50, H: 10}, tr.Of[inner].Rect(), "held once, by the fixed box around it")
	assert.Equal(t, float32(2100), tr.Root.Content.Y, "a fixed box adds nothing to what scrolls")

	dom.Data(root).SetScroll(geom.V2(0, 700))
	Refresh(tr, root)
	assert.Equal(t, geom.Rect{Y: 20, W: 50, H: 30}, tr.Of[bar].Rect())
}

func TestAnAbsoluteBoxOfThePageAddsToWhatScrolls(t *testing.T) {
	low := el(dom.Div, func(st *computed.Computed) {
		st.Position = computed.Absolute
		st.Inset.Top, st.Inset.Left = computed.Px(900), computed.Px(0)
		st.Size = computed.Size[computed.Length]{Width: computed.Px(50), Height: computed.Px(50)}
	})
	tr := lay(scrollingRoot(0, 200, blockOf(100, nil), low), 400)
	assert.Equal(t, float32(950), tr.Root.Content.Y)
	assert.Equal(t, float32(700), tr.Of[low].Rect().Y, "it scrolls with the page")
}

func TestStickySticksToAScrolledViewport(t *testing.T) {
	header := blockOf(10, stickyTop(5))
	root := scrollingRoot(0, 300, blockOf(100, nil), header, blockOf(2000, nil))
	tr := lay(root, 400)
	assert.Equal(t, float32(5), tr.Of[header].Rect().Y)

	dom.Data(root).SetScroll(geom.V2(0, 50))
	Refresh(tr, root)
	assert.Equal(t, float32(50), tr.Of[header].Rect().Y, "back in the flow, 100 down the page")
}

func TestAHiddenViewportStillHoldsItsOffset(t *testing.T) {
	root := scrollingRoot(0, 300, blockOf(2000, nil))
	dom.Data(root).Style.Viewport.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden,
		Height: computed.Hidden}
	tr := lay(root, 400)
	assert.Equal(t, geom.V2(0, 300), tr.Root.Scroll, "overflow: hidden scrolls by code, as an element's")
}

// TestAnAbsoluteBoxEmptyOnAnAxisLeavesThePageAsItIs places absolute boxes
// of no height and of no width far down and across a page in a viewport
// that scrolls: neither makes the page longer or wider, as Chrome, where a
// box with an area does.
func TestAnAbsoluteBoxEmptyOnAnAxisLeavesThePageAsItIs(t *testing.T) {
	at := func(top, left, w, h float32) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.Block
			st.Position = computed.Absolute
			st.Inset.Top = computed.Px(top)
			st.Inset.Left = computed.Px(left)
			st.Size.Width = computed.Px(w)
			st.Size.Height = computed.Px(h)
		})
	}
	flat := at(1000, 10, 20, 0)
	thin := at(10, 1000, 0, 20)
	tr := lay(scrollingRoot(0, 0, flat, thin), 400)
	assert.Equal(t, geom.V2(400, 600), tr.Root.Content, "empty boxes: the viewport's own size")

	boxed := at(1000, 10, 20, 5)
	tr = lay(scrollingRoot(0, 0, boxed), 400)
	assert.Equal(t, geom.V2(400, 1005), tr.Root.Content, "a box with an area reaches down to its end")
}
