package layout //nolint:testpackage // tests calc-size() sizes of flex items on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func flexItemOf(width, basis style.Length) func(*style.Computed) {
	return func(st *style.Computed) {
		st.Display = style.Block
		st.Size.Width = width
		st.Basis = basis
		st.Shrink = 0
	}
}

func TestCalcSizeWorksOnAFlexItemsMainSize(t *testing.T) {
	auto := style.Length{Kind: style.Auto}
	plain := el(dom.Div, flexItemOf(auto, auto), text("HH"))
	wider := el(dom.Div, flexItemOf(style.Length{Kind: style.Auto, Sized: true, Scale: 1, Px: 20}, auto), text("HH"))
	based := el(dom.Div, flexItemOf(auto, style.Length{Kind: style.MaxContent, Sized: true, Scale: 2}), text("HH"))
	row := func(st *style.Computed) { st.Display = style.FlexDisplay }
	tr := lay(el(dom.Div, block, el(dom.Div, row, plain), el(dom.Div, row, wider), el(dom.Div, row, based)), 400)

	assert.InDelta(t, tr.Of[plain].Size.X+20, tr.Of[wider].Size.X, 0.001, "its content's width and 20 more")
	assert.InDelta(t, tr.Of[plain].Size.X*2, tr.Of[based].Size.X, 0.001, "a basis of twice its max-content width")
}
