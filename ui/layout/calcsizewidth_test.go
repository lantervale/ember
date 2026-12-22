package layout //nolint:testpackage // tests calc-size() widths on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func widthSized(basis computed.LengthKind, scale, px float32, sizing computed.BoxSizing) func(*computed.Computed) {
	return func(st *computed.Computed) {
		block(st)
		st.Size.Width = computed.Length{Kind: basis, Sized: true, Scale: scale, Px: px}
		st.Padding = computed.All(computed.Px(5))
		st.BoxSizing = sizing
	}
}

func fitContent(st *computed.Computed) {
	block(st)
	st.Size.Width = computed.Length{Kind: computed.FitContent}
	st.Padding = computed.All(computed.Px(5))
}

func TestCalcSizeWorksOnTheBlocksWidth(t *testing.T) {
	half := el(dom.Div, widthSized(computed.Auto, 0.5, 0, computed.ContentBox), text("HH"))
	halfBorderBox := el(dom.Div, widthSized(computed.Auto, 0.5, 0, computed.BorderBox), text("HH"))
	fit := el(dom.Div, fitContent, text("HH"))
	fitMore := el(dom.Div, widthSized(computed.FitContent, 1, 20, computed.ContentBox), text("HH"))
	tr := lay(el(dom.Div, block, half, halfBorderBox, fit, fitMore), 200)

	assert.InDelta(t, 105, tr.Of[half].Size.X, 0.001, "half the 190 the content stretches to, then the padding")
	assert.InDelta(t, 100, tr.Of[halfBorderBox].Size.X, 0.001, "half the border box's 200")
	assert.InDelta(t, tr.Of[fit].Size.X+20, tr.Of[fitMore].Size.X, 0.001, "the fit-content width and 20 more")
}

func positioned(width computed.Length, inset computed.Sides[computed.Length]) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display, st.Position, st.Inset = computed.Block, computed.Absolute, inset
		st.Size.Width = width
	}
}

func TestCalcSizeWorksOnAPositionedBoxsWidth(t *testing.T) {
	auto := computed.Length{Kind: computed.Auto}
	free := computed.Sides[computed.Length]{Top: auto, Right: auto, Bottom: auto, Left: auto}
	between := computed.Sides[computed.Length]{Top: computed.Px(0), Right: computed.Px(0), Bottom: auto,
		Left: computed.Px(0)}

	plain := el(dom.Div, positioned(computed.Length{Kind: computed.MaxContent}, free), text("HH"))
	more := el(dom.Div, positioned(computed.Length{Kind: computed.MaxContent, Sized: true, Scale: 1, Px: 20}, free),
		text("HH"))
	quarter := el(dom.Div, positioned(computed.Length{Kind: computed.Stretch, Sized: true, Scale: 0.25}, free), text("HH"))
	half := el(dom.Div, positioned(computed.Length{Kind: computed.Auto, Sized: true, Scale: 0.5}, between), text("HH"))
	cb := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Position, st.Size.Height = computed.Block, computed.Relative, computed.Px(100)
	}, plain, more, quarter, half)
	tr := lay(el(dom.Div, block, cb), 400)

	assert.InDelta(t, tr.Of[plain].Size.X+20, tr.Of[more].Size.X, 0.001, "the max-content width and 20 more")
	assert.InDelta(t, 100, tr.Of[quarter].Size.X, 0.001, "a quarter of the containing block it stretches to")
	assert.InDelta(t, 200, tr.Of[half].Size.X, 0.001, "half the room between its insets")
}
