package layout //nolint:testpackage // tests calc-size() min and max sizes on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestCalcSizeWorksOnMinAndMaxSizes(t *testing.T) {
	atLeast := el(dom.Div, func(st *computed.Computed) {
		block(st)
		st.Size.Width = computed.Px(100)
		st.MinSize.Width = computed.Length{Kind: computed.Auto, Sized: true, Scale: 1, Px: 150}
	}, text("HH"))
	atMost := el(dom.Div, func(st *computed.Computed) {
		block(st)
		st.MaxSize.Width = computed.Length{Kind: computed.Stretch, Sized: true, Scale: 0.5}
		st.Padding = computed.All(computed.Px(5))
		st.BoxSizing = computed.ContentBox
	}, text("HH"))
	tr := lay(el(dom.Div, block, atLeast, atMost), 200)

	assert.InDelta(t, 150, tr.Of[atLeast].Size.X, 0.001, "an auto minimum of nothing, and 150px")
	assert.InDelta(t, 105, tr.Of[atMost].Size.X, 0.001, "half the 190 the content stretches to, then the padding")
}
