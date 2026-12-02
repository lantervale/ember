package layout //nolint:testpackage // tests calc-size() widths on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func widthSized(basis style.LengthKind, scale, px float32, sizing style.BoxSizing) func(*style.Computed) {
	return func(st *style.Computed) {
		block(st)
		st.Size.Width = style.Length{Kind: basis, Sized: true, Scale: scale, Px: px}
		st.Padding = style.All(style.Px(5))
		st.BoxSizing = sizing
	}
}

func fitContent(st *style.Computed) {
	block(st)
	st.Size.Width = style.Length{Kind: style.FitContent}
	st.Padding = style.All(style.Px(5))
}

func TestCalcSizeWorksOnTheBlocksWidth(t *testing.T) {
	half := el(dom.Div, widthSized(style.Auto, 0.5, 0, style.ContentBox), text("HH"))
	halfBorderBox := el(dom.Div, widthSized(style.Auto, 0.5, 0, style.BorderBox), text("HH"))
	fit := el(dom.Div, fitContent, text("HH"))
	fitMore := el(dom.Div, widthSized(style.FitContent, 1, 20, style.ContentBox), text("HH"))
	tr := lay(el(dom.Div, block, half, halfBorderBox, fit, fitMore), 200)

	assert.InDelta(t, 105, tr.Of[half].Size.X, 0.001, "half the 190 the content stretches to, then the padding")
	assert.InDelta(t, 100, tr.Of[halfBorderBox].Size.X, 0.001, "half the border box's 200")
	assert.InDelta(t, tr.Of[fit].Size.X+20, tr.Of[fitMore].Size.X, 0.001, "the fit-content width and 20 more")
}

func positioned(width style.Length, inset style.Sides[style.Length]) func(*style.Computed) {
	return func(st *style.Computed) {
		st.Display, st.Position, st.Inset = style.Block, style.Absolute, inset
		st.Size.Width = width
	}
}

func TestCalcSizeWorksOnAPositionedBoxsWidth(t *testing.T) {
	auto := style.Length{Kind: style.Auto}
	free := style.Sides[style.Length]{Top: auto, Right: auto, Bottom: auto, Left: auto}
	between := style.Sides[style.Length]{Top: style.Px(0), Right: style.Px(0), Bottom: auto, Left: style.Px(0)}

	plain := el(dom.Div, positioned(style.Length{Kind: style.MaxContent}, free), text("HH"))
	more := el(dom.Div, positioned(style.Length{Kind: style.MaxContent, Sized: true, Scale: 1, Px: 20}, free), text("HH"))
	quarter := el(dom.Div, positioned(style.Length{Kind: style.Stretch, Sized: true, Scale: 0.25}, free), text("HH"))
	half := el(dom.Div, positioned(style.Length{Kind: style.Auto, Sized: true, Scale: 0.5}, between), text("HH"))
	cb := el(dom.Div, func(st *style.Computed) {
		st.Display, st.Position, st.Size.Height = style.Block, style.Relative, style.Px(100)
	}, plain, more, quarter, half)
	tr := lay(el(dom.Div, block, cb), 400)

	assert.InDelta(t, tr.Of[plain].Size.X+20, tr.Of[more].Size.X, 0.001, "the max-content width and 20 more")
	assert.InDelta(t, 100, tr.Of[quarter].Size.X, 0.001, "a quarter of the containing block it stretches to")
	assert.InDelta(t, 200, tr.Of[half].Size.X, 0.001, "half the room between its insets")
}
