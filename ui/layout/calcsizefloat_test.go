package layout //nolint:testpackage // tests calc-size() widths of floats on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func floated(width computed.Length) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display, st.Float = computed.Block, computed.FloatLeft
		st.Size.Width = width
		st.Padding = computed.All(computed.Px(5))
		st.BoxSizing = computed.ContentBox
	}
}

func TestCalcSizeWorksOnAFloatsWidth(t *testing.T) {
	plain := el(dom.Div, floated(computed.Length{Kind: computed.Auto}), text("HH"))
	more := el(dom.Div, floated(computed.Length{Kind: computed.Auto, Sized: true, Scale: 1, Px: 20}), text("HH"))
	half := el(dom.Div, floated(computed.Length{Kind: computed.Stretch, Sized: true, Scale: 0.5}), text("HH"))
	tr := lay(el(dom.Div, block, el(dom.Div, block, plain), el(dom.Div, block, more), el(dom.Div, block, half)), 200)

	assert.InDelta(t, tr.Of[plain].Size.X+20, tr.Of[more].Size.X, 0.001, "its shrink-to-fit width and 20 more")
	assert.InDelta(t, 105, tr.Of[half].Size.X, 0.001, "half the 190 the content stretches to, then the padding")
}
