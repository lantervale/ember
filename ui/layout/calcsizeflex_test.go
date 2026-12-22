package layout //nolint:testpackage // tests calc-size() sizes of flex items on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func flexItemOf(width, basis computed.Length) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Width = width
		st.Basis = basis
		st.Shrink = 0
	}
}

func TestCalcSizeWorksOnAFlexItemsMainSize(t *testing.T) {
	auto := computed.Length{Kind: computed.Auto}
	plain := el(dom.Div, flexItemOf(auto, auto), text("HH"))
	wider := el(dom.Div, flexItemOf(computed.Length{Kind: computed.Auto, Sized: true, Scale: 1, Px: 20}, auto), text("HH"))
	based := el(dom.Div, flexItemOf(auto, computed.Length{Kind: computed.MaxContent, Sized: true, Scale: 2}), text("HH"))
	row := func(st *computed.Computed) { st.Display = computed.FlexDisplay }
	tr := lay(el(dom.Div, block, el(dom.Div, row, plain), el(dom.Div, row, wider), el(dom.Div, row, based)), 400)

	assert.InDelta(t, tr.Of[plain].Size.X+20, tr.Of[wider].Size.X, 0.001, "its content's width and 20 more")
	assert.InDelta(t, tr.Of[plain].Size.X*2, tr.Of[based].Size.X, 0.001, "a basis of twice its max-content width")
}
