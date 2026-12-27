package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func blockOf(h float32, edit func(*computed.Computed), children ...*dom.Node) *dom.Node {
	return el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Height = computed.Px(h)
		if edit != nil {
			edit(st)
		}
	}, children...)
}

func scrollBox(scroll float32, children ...*dom.Node) *dom.Node {
	b := blockOf(100, func(st *computed.Computed) {
		st.Size.Width = computed.Px(100)
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}, children...)
	dom.Data(b).SetScroll(geom.V2(0, scroll))
	return b
}

func stickyTop(top float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Position = computed.Sticky
		st.Inset.Top = computed.Px(top)
	}
}

func TestStickyStaysInFlowUntilReached(t *testing.T) {
	header := blockOf(10, stickyTop(0))
	sc := scrollBox(10, blockOf(20, nil), header, blockOf(500, nil))
	tr := lay(el(dom.Div, block, sc), 400)
	assert.Equal(t, float32(20), tr.Of[header].Pos.Y)
}

func TestStickySticksToTheScrollportTop(t *testing.T) {
	header := blockOf(10, stickyTop(5))
	sc := scrollBox(50, blockOf(20, nil), header, blockOf(500, nil))
	tr := lay(el(dom.Div, block, sc), 400)
	assert.Equal(t, float32(55), tr.Of[header].Pos.Y, "the scroll offset plus top")
	assert.Equal(t, tr.Of[sc].Rect().Y+5, tr.Of[header].Rect().Y)
}

func TestStickyStaysInItsContainingBlock(t *testing.T) {
	header := blockOf(10, stickyTop(0))
	section := blockOf(60, nil, header)
	sc := scrollBox(100, section, blockOf(500, nil))
	tr := lay(el(dom.Div, block, sc), 400)
	assert.Equal(t, float32(50), tr.Of[header].Pos.Y, "its bottom meets the section's bottom")
}

func TestStickyBottomSticksToTheScrollportBottom(t *testing.T) {
	footer := blockOf(20, func(st *computed.Computed) {
		st.Position = computed.Sticky
		st.Inset.Bottom = computed.Px(0)
	})
	sc := scrollBox(0, blockOf(150, nil), footer)
	tr := lay(el(dom.Div, block, sc), 400)
	assert.Equal(t, float32(80), tr.Of[footer].Pos.Y)
}

func TestAStickyTableHeaderSticksWithinTheTable(t *testing.T) {
	th := cell("Name", stickyTop(0))
	var rows []*dom.Node
	for range 20 {
		rows = append(rows, row(cell("tile")))
	}
	tb := table(el(dom.Thead, nil, row(th)), el(dom.Tbody, nil, rows...))
	sc := scrollBox(100, tb)
	tr := lay(el(dom.Div, block, sc), 400)
	assert.InDelta(t, tr.Of[sc].Rect().Y, tr.Of[th].Rect().Y, 0.01,
		"a header cell sticks to the scrollport, not held in its row")
}

// TestStickySkipsTheAxesAScrollerClips lays two single-axis scrollers one in the
// other: the sticky box keeps its left from the inner one, which scrolls across,
// and its top from the outer one, the inner one clipping that axis, as Chrome.
func TestStickySkipsTheAxesAScrollerClips(t *testing.T) {
	sticky := blockOf(10, func(st *computed.Computed) {
		st.Position = computed.Sticky
		st.Size.Width = computed.Px(10)
		st.Inset.Top = computed.Px(10)
		st.Inset.Left = computed.Px(20)
	})
	spacer := blockOf(400, func(st *computed.Computed) { st.Size.Width = computed.Px(400) })
	inner := blockOf(200, func(st *computed.Computed) {
		st.Size.Width = computed.Px(100)
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Scroll, Height: computed.Clip}
	}, sticky, spacer)
	dom.Data(inner).SetScroll(geom.V2(50, 0))
	outer := blockOf(100, func(st *computed.Computed) {
		st.Size.Width = computed.Px(100)
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Clip, Height: computed.Scroll}
	}, inner)
	dom.Data(outer).SetScroll(geom.V2(0, 60))

	tr := lay(el(dom.Div, block, outer), 400)

	from := tr.Of[outer].Rect()
	at := tr.Of[sticky].Rect()
	assert.Equal(t, float32(20), at.X-from.X, "left from the inner scroller")
	assert.Equal(t, float32(10), at.Y-from.Y, "top from the outer scroller, past the clipped inner one")
}

// TestStickyBottomHoldsInAReversedScroller scrolls a column-reverse flex scroller
// to its start, above its scrollport: the sticky box with bottom: 0 stays at the
// bottom of the scrollport, its containing block reaching up to the scroll start.
func TestStickyBottomHoldsInAReversedScroller(t *testing.T) {
	sticky := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Position = computed.Sticky
		st.Inset.Bottom = computed.Px(0)
		st.Size.Width = computed.Px(50)
		st.MinSize.Height = computed.Px(50)
	})
	tall := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.MinSize.Height = computed.Px(400)
	})
	sc := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.FlexDisplay
		st.Direction = computed.ColumnReverse
		st.Position = computed.Relative
		st.Size = computed.Size[computed.Length]{Width: computed.Px(100), Height: computed.Px(100)}
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Visible, Height: computed.Scroll}
		st.ScrollbarNone = true
		st.ScrollbarWidth = 0
	}, sticky, tall)
	dom.Data(sc).SetScroll(geom.V2(0, -400))

	tr := lay(el(dom.Div, block, sc), 400)

	assert.Equal(t, geom.V2(0, -350), tr.Of[sc].Scroll, "clamped to the scroll start")
	assert.Equal(t, geom.Rect{X: 0, Y: 50, W: 50, H: 50}, tr.Of[sticky].Rect(), "at the bottom of the scrollport")
}

// TestAStickyBoxTooTallForItsInsetsKeepsTheStartOne holds a 200px sticky box with
// top: 20px and bottom: 0 in a 100px scroller: both insets cannot hold, and the top
// one wins at every scroll offset, as Chrome.
func TestAStickyBoxTooTallForItsInsetsKeepsTheStartOne(t *testing.T) {
	for _, c := range []struct{ scroll, want float32 }{
		{0, 20},
		{160, 180},
		{220, 240},
		{500, 400},
	} {
		tall := blockOf(200, func(st *computed.Computed) {
			st.Position = computed.Sticky
			st.Inset.Top = computed.Px(20)
			st.Inset.Bottom = computed.Px(0)
		})
		sc := scrollBox(c.scroll, blockOf(200, nil), tall, blockOf(200, nil))

		tr := lay(el(dom.Div, block, sc), 400)

		assert.Equal(t, c.want, tr.Of[tall].Pos.Y, "scrolled by %v", c.scroll)
	}
}

// TestAStickyBoxTooWideForItsInsetsKeepsItsContainersStartOne lays a 200px sticky box
// with left: 0 and right: 0 in a right-to-left flex row of 600px, in a 100px scroller: the
// right inset, the container's inline start, wins, as Chrome.
func TestAStickyBoxTooWideForItsInsetsKeepsItsContainersStartOne(t *testing.T) {
	pad := func() *dom.Node {
		return blockOf(100, func(st *computed.Computed) { st.Size.Width = computed.Px(200) })
	}
	wide := blockOf(100, func(st *computed.Computed) {
		st.Position = computed.Sticky
		st.Size.Width = computed.Px(200)
		st.Inset.Left = computed.Px(0)
		st.Inset.Right = computed.Px(0)
	})
	row := blockOf(100, func(st *computed.Computed) {
		st.Display = computed.FlexDisplay
		st.Position = computed.Relative
		st.Size.Width = computed.Px(600)
		st.Dir = computed.RTL
	}, pad(), wide, pad())
	sc := scrollBox(0, row)
	dom.Data(sc).SetScroll(geom.V2(180, 0))

	tr := lay(el(dom.Div, block, sc), 400)

	assert.Equal(t, float32(200), tr.Of[wide].Pos.X-tr.Of[wide].Sticky.X, "between the pads, from the right")
	assert.Equal(t, float32(80), tr.Of[wide].Pos.X, "held by its right inset")
}

// TestNestedStickyBoxesCountTheOuterOnesMove sticks a box inside a sticky box: once
// both stick, the inner one stands 10px below the outer one's top, its insets' difference,
// not its own full move again, and it never leaves the stuck outer box.
func TestNestedStickyBoxesCountTheOuterOnesMove(t *testing.T) {
	inner := blockOf(50, stickyTop(60))
	outer := blockOf(100, stickyTop(50), inner)
	sc := scrollBox(400, blockOf(300, nil), outer, blockOf(600, nil))

	tr := lay(el(dom.Div, block, sc), 400)

	assert.Equal(t, float32(450), tr.Of[outer].Pos.Y, "stuck 50px under the scrollport's top")
	assert.Equal(t, float32(10), tr.Of[inner].Pos.Y, "stuck 60px under it: 10px into the outer box")
}

// TestAStickyBoxStaysInsideItsScrollersPadding scrolls a scroller with 20px of
// padding above and below: the sticky box with top: 0 sticks 20px under the
// scrollport's top, in the content area, and never past its container's end.
func TestAStickyBoxStaysInsideItsScrollersPadding(t *testing.T) {
	sticky := blockOf(100, stickyTop(0))
	container := blockOf(300, nil, blockOf(100, nil), sticky)
	contents := blockOf(500, nil, blockOf(100, nil), container)
	sc := blockOf(200, func(st *computed.Computed) {
		st.Position = computed.Relative
		st.Size.Width = computed.Px(100)
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		st.Padding.Top, st.Padding.Bottom = computed.Px(20), computed.Px(20)
	}, contents)

	dom.Data(sc).SetScroll(geom.V2(0, 250))
	tr := lay(el(dom.Div, block, sc), 400)
	assert.Equal(t, float32(150), tr.Of[sticky].Pos.Y, "stuck 20px under the scrolled top: 270 in the scroller")

	dom.Data(sc).SetScroll(geom.V2(0, 315))
	tr = lay(el(dom.Div, block, sc), 400)
	assert.Equal(t, float32(200), tr.Of[sticky].Pos.Y, "held at its container's end")
}
