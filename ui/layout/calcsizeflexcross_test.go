package layout //nolint:testpackage // tests calc-size() cross sizes of flex items on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func crossSized(height computed.Length) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Height = height
		st.Padding = computed.All(computed.Px(5))
		st.BoxSizing = computed.ContentBox
	}
}

func TestCalcSizeWorksOnAFlexItemsCrossSize(t *testing.T) {
	half := el(dom.Div, crossSized(computed.Length{Kind: computed.Auto, Sized: true, Scale: 0.5}), text("HH"))
	less := el(dom.Div, crossSized(computed.Length{Kind: computed.Stretch, Sized: true, Scale: 1, Px: -30}), text("HH"))
	row := func(st *computed.Computed) {
		st.Display = computed.FlexDisplay
		st.Size.Height = computed.Px(120)
	}
	tr := lay(el(dom.Div, block, el(dom.Div, row, half), el(dom.Div, row, less)), 400)

	assert.InDelta(t, 65, tr.Of[half].Size.Y, 0.001, "half the 110 the content stretches to, then the padding")
	assert.InDelta(t, 90, tr.Of[less].Size.Y, 0.001, "the 110 it stretches to less 30, then the padding")
}
