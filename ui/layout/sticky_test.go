package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func blockOf(h float32, edit func(*style.Computed), children ...*dom.Node) *dom.Node {
	return el(dom.Div, func(st *style.Computed) {
		st.Display = style.Block
		st.Size.Height = style.Px(h)
		if edit != nil {
			edit(st)
		}
	}, children...)
}

func scrollBox(scroll float32, children ...*dom.Node) *dom.Node {
	b := blockOf(100, func(st *style.Computed) {
		st.Size.Width = style.Px(100)
		st.Overflow = style.Size[style.Overflow]{Width: style.Hidden, Height: style.Hidden}
	}, children...)
	dom.Data(b).Scroll = geom.V2(0, scroll)
	return b
}

func stickyTop(top float32) func(*style.Computed) {
	return func(st *style.Computed) {
		st.Position = style.Sticky
		st.Inset.Top = style.Px(top)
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
	footer := blockOf(20, func(st *style.Computed) {
		st.Position = style.Sticky
		st.Inset.Bottom = style.Px(0)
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
	sticky := blockOf(10, func(st *style.Computed) {
		st.Position = style.Sticky
		st.Size.Width = style.Px(10)
		st.Inset.Top = style.Px(10)
		st.Inset.Left = style.Px(20)
	})
	spacer := blockOf(400, func(st *style.Computed) { st.Size.Width = style.Px(400) })
	inner := blockOf(200, func(st *style.Computed) {
		st.Size.Width = style.Px(100)
		st.Overflow = style.Size[style.Overflow]{Width: style.Scroll, Height: style.Clip}
	}, sticky, spacer)
	dom.Data(inner).Scroll = geom.V2(50, 0)
	outer := blockOf(100, func(st *style.Computed) {
		st.Size.Width = style.Px(100)
		st.Overflow = style.Size[style.Overflow]{Width: style.Clip, Height: style.Scroll}
	}, inner)
	dom.Data(outer).Scroll = geom.V2(0, 60)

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
	sticky := el(dom.Div, func(st *style.Computed) {
		st.Display = style.Block
		st.Position = style.Sticky
		st.Inset.Bottom = style.Px(0)
		st.Size.Width = style.Px(50)
		st.MinSize.Height = style.Px(50)
	})
	tall := el(dom.Div, func(st *style.Computed) {
		st.Display = style.Block
		st.MinSize.Height = style.Px(400)
	})
	sc := el(dom.Div, func(st *style.Computed) {
		st.Display = style.FlexDisplay
		st.Direction = style.ColumnReverse
		st.Position = style.Relative
		st.Size = style.Size[style.Length]{Width: style.Px(100), Height: style.Px(100)}
		st.Overflow = style.Size[style.Overflow]{Width: style.Visible, Height: style.Scroll}
		st.ScrollbarNone = true
		st.ScrollbarWidth = 0
	}, sticky, tall)
	dom.Data(sc).Scroll = geom.V2(0, -400)

	tr := lay(el(dom.Div, block, sc), 400)

	assert.Equal(t, geom.V2(0, -350), tr.Of[sc].Scroll, "clamped to the scroll start")
	assert.Equal(t, geom.Rect{X: 0, Y: 50, W: 50, H: 50}, tr.Of[sticky].Rect(), "at the bottom of the scrollport")
}
