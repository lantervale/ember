package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestAFitContentBoxIsAsTallAsItsContentAtItsClampedWidth(t *testing.T) {
	icon := blockOf(40, nil)
	text := el(dom.P, block, text("HHHH HHHH HHHH HHHH"))
	fixed := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.FlexDisplay
		st.Direction = computed.Column
		st.Position = computed.FixedPosition
		st.Size = computed.Size[computed.Length]{Width: computed.Length{Kind: computed.FitContent},
			Height: computed.Length{Kind: computed.FitContent}}
		st.MaxSize.Width = computed.Px(100)
		st.Padding.Bottom = computed.Px(16)
	}, icon, text)
	tr := lay(el(dom.Div, block, fixed), 400)
	assert.Equal(t, float32(100), tr.Of[fixed].Size.X, "fit-content clamped by max-width")
	assert.Equal(t, float32(40), tr.Of[icon].Size.Y, "nothing shrinks")
	assert.Equal(t, float32(40+2*10+16), tr.Of[fixed].Size.Y, "two lines at 100 wide, then the padding")
}

func TestAnAutoSizedBoxIsAsTallAsItsContentAtItsClampedWidth(t *testing.T) {
	icon := blockOf(40, nil)
	text := el(dom.P, block, text("HHHH HHHH HHHH HHHH"))
	fixed := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.FlexDisplay
		st.Direction = computed.Column
		st.Position = computed.FixedPosition
		st.MaxSize.Width = computed.Px(100)
	}, icon, text)
	tr := lay(el(dom.Div, block, fixed), 400)
	assert.Equal(t, float32(100), tr.Of[fixed].Size.X)
	assert.Equal(t, float32(40+2*10), tr.Of[fixed].Size.Y)
}

func TestAFitContentHeightMeasuresAtTheClampedStretchWidth(t *testing.T) {
	icon := blockOf(40, nil)
	text := el(dom.P, block, text("HHHH HHHH HHHH HHHH"))
	fixed := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.FlexDisplay
		st.Direction = computed.Column
		st.Position = computed.FixedPosition
		st.Inset = computed.Sides[computed.Length]{Top: computed.Px(0), Right: computed.Px(0), Bottom: computed.Px(0),
			Left: computed.Px(0)}
		st.Size.Height = computed.Length{Kind: computed.FitContent}
		st.MaxSize.Width = computed.Px(100)
	}, icon, text)
	tr := lay(el(dom.Div, block, fixed), 400)
	assert.Equal(t, float32(100), tr.Of[fixed].Size.X)
	assert.Equal(t, float32(40+2*10), tr.Of[fixed].Size.Y)
}

func TestAnAbsoluteBoxInAHiddenSubtreeIsZero(t *testing.T) {
	abs := el(dom.Span, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Position = computed.Absolute
		st.Size = computed.Size[computed.Length]{Width: computed.Px(5), Height: computed.Px(5)}
	})
	glyph := el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; st.Position = computed.Relative }, abs)
	hidden := el(dom.Div, func(st *computed.Computed) { st.Display = computed.DisplayNone }, el(dom.Div, block, glyph))
	parent := el(dom.Div, block, hidden)
	tr := lay(el(dom.Div, block, blockOf(30, nil), parent), 400)
	assert.Equal(t, geom.Rect{}, tr.Of[abs].Rect(), "nothing shows under display: none")
}

func TestATextNodesBoxIsItsTextsOnTheLines(t *testing.T) {
	words := text("HH HHH")
	p := el(dom.P, func(st *computed.Computed) { st.Display = computed.Block; st.TextAlign = computed.Center }, words)
	tr := lay(el(dom.Div, block, p), 100)
	b := tr.Of[words]
	if assert.NotNil(t, b) {
		assert.Equal(t, geom.Rect{X: 20, Y: 0, W: 60, H: 10}, b.Rect(), "centred in 100")
	}
}

func TestAnAbsoluteTableKeepsItsOwnSizeBetweenInsets(t *testing.T) {
	inset := computed.Sides[computed.Length]{Top: computed.Px(0), Right: computed.Px(1), Bottom: computed.Px(0),
		Left: computed.Px(1)}
	table := el(dom.Table, func(st *computed.Computed) {
		st.Display, st.Table, st.Position, st.Inset = computed.Block, true, computed.Absolute, inset
	}, el(dom.Tr, nil, el(dom.Td, nil, text("HH"))))
	box := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Position, st.Inset = computed.Block, computed.Absolute, inset
	}, text("HH"))
	cb := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Position, st.Size.Height = computed.Block, computed.Relative, computed.Px(100)
	}, table, box)
	tr := lay(el(dom.Div, block, cb), 400)
	assert.Equal(t, geom.V2(20, 10), tr.Of[table].Size, "a table is as large as its cells")
	assert.Equal(t, geom.V2(398, 100), tr.Of[box].Size, "a block fills the room between its insets")
}
