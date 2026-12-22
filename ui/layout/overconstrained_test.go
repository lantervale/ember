package layout //nolint:testpackage // tests the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestAnOverConstrainedBlockInRightToLeftGivesWayOnTheLeft(t *testing.T) {
	rtl := func(w float32, margin computed.Length) func(*computed.Computed) {
		return func(st *computed.Computed) {
			st.Dir = computed.RTL
			st.Size.Width = computed.Px(w)
			st.Margin.Right = margin
		}
	}
	inner := blockOf(10, rtl(40, computed.Px(-100)))
	narrow := blockOf(10, rtl(0, computed.Px(50)), inner)
	wide := blockOf(10, rtl(100, computed.Px(150)))
	root := blockOf(20, rtl(0, computed.Px(0)), narrow, wide)
	tr := lay(root, 400)
	assert.InDelta(t, -50, tr.Of[narrow].Rect().X, 0.01, "its right margin kept with no room left at all")
	assert.InDelta(t, 10, tr.Of[inner].Rect().X, 0.01, "a negative right margin past its container's right")
	assert.InDelta(t, -250, tr.Of[wide].Rect().X, 0.01)
}

func TestARelativeInlineBlockMovesFromItsPlaceOnTheLine(t *testing.T) {
	moved := el(dom.Span, func(st *computed.Computed) {
		st.Display, st.Position = computed.InlineBlock, computed.Relative
		st.Size.Width, st.Size.Height = computed.Px(20), computed.Px(10)
		st.Inset.Left, st.Inset.Top = computed.Px(30), computed.Px(5)
	})
	tr := lay(el(dom.Div, width(100), text("HH"), moved), 200)
	assert.InDelta(t, 20+30, tr.Of[moved].Rect().X, 0.01)
	assert.InDelta(t, 5, tr.Of[moved].Rect().Y, 0.01)
}

func TestRightWinsOverLeftOnARelativeBoxInRightToLeft(t *testing.T) {
	moved := blockOf(10, func(st *computed.Computed) {
		st.Dir, st.Position = computed.RTL, computed.Relative
		st.Size.Width = computed.Px(50)
		st.Inset.Left, st.Inset.Right = computed.Px(30), computed.Px(20)
	})
	ltr := blockOf(10, func(st *computed.Computed) {
		st.Position = computed.Relative
		st.Size.Width = computed.Px(50)
		st.Inset.Left, st.Inset.Right = computed.Px(30), computed.Px(20)
	})
	root := blockOf(20, func(st *computed.Computed) { st.Dir, st.Size.Width = computed.RTL, computed.Px(100) }, moved)
	tr := lay(el(dom.Div, nil, root, blockOf(10, nil, ltr)), 400)
	assert.InDelta(t, 30, tr.Of[moved].Rect().X, 0.01, "at the right, 20 left of it")
	assert.InDelta(t, 30, tr.Of[ltr].Rect().X, 0.01, "left wins in left-to-right")
}
