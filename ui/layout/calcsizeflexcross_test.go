package layout //nolint:testpackage // tests calc-size() cross sizes of flex items on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func crossSized(height style.Length) func(*style.Computed) {
	return func(st *style.Computed) {
		st.Display = style.Block
		st.Size.Height = height
		st.Padding = style.All(style.Px(5))
		st.BoxSizing = style.ContentBox
	}
}

func TestCalcSizeWorksOnAFlexItemsCrossSize(t *testing.T) {
	half := el(dom.Div, crossSized(style.Length{Kind: style.Auto, Sized: true, Scale: 0.5}), text("HH"))
	less := el(dom.Div, crossSized(style.Length{Kind: style.Stretch, Sized: true, Scale: 1, Px: -30}), text("HH"))
	row := func(st *style.Computed) {
		st.Display = style.FlexDisplay
		st.Size.Height = style.Px(120)
	}
	tr := lay(el(dom.Div, block, el(dom.Div, row, half), el(dom.Div, row, less)), 400)

	assert.InDelta(t, 65, tr.Of[half].Size.Y, 0.001, "half the 110 the content stretches to, then the padding")
	assert.InDelta(t, 90, tr.Of[less].Size.Y, 0.001, "the 110 it stretches to less 30, then the padding")
}
