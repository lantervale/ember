package layout //nolint:testpackage // tests calc-size() heights on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func calcSized(scale, px float32, borderBox bool) func(*computed.Computed) {
	return func(st *computed.Computed) {
		block(st)
		st.Size.Height = computed.Length{Kind: computed.Auto, Sized: true, Scale: scale, Px: px}
		st.Padding = computed.All(computed.Px(5))
		st.BoxSizing = computed.ContentBox
		if borderBox {
			st.BoxSizing = computed.BorderBox
		}
	}
}

func TestCalcSizeWorksOnTheAutoHeight(t *testing.T) {
	half := el(dom.Div, calcSized(0.5, 0, false), text("HH"))
	more := el(dom.Div, calcSized(1, 20, false), text("HH"))
	bb := el(dom.Div, calcSized(0.5, 0, true), text("HH"))
	tr := lay(el(dom.Div, block, half, more, bb), 200)
	assert.InDelta(t, 15, tr.Of[half].Size.Y, 0.001, "half the content's 10, then the padding")
	assert.InDelta(t, 40, tr.Of[more].Size.Y, 0.001)
	assert.InDelta(t, 10, tr.Of[bb].Size.Y, 0.001, "half the border box's 20")
}
