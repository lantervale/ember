package layout //nolint:testpackage // tests content keywords in min and max widths on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestAContentKeywordLimitsABlocksWidth(t *testing.T) {
	plain := el(dom.Div, func(st *computed.Computed) {
		block(st)
		st.Size.Width = computed.Length{Kind: computed.MaxContent}
	}, text("HH HH"))
	atLeast := el(dom.Div, func(st *computed.Computed) {
		block(st)
		st.Size.Width = computed.Px(20)
		st.MinSize.Width = computed.Length{Kind: computed.MaxContent}
	}, text("HH HH"))
	atMost := el(dom.Div, func(st *computed.Computed) {
		block(st)
		st.MaxSize.Width = computed.Length{Kind: computed.MaxContent, Sized: true, Scale: 1, Px: 10}
	}, text("HH HH"))
	tr := lay(el(dom.Div, block, plain, atLeast, atMost), 400)

	assert.InDelta(t, tr.Of[plain].Size.X, tr.Of[atLeast].Size.X, 0.001, "no narrower than its max-content width")
	assert.InDelta(t, tr.Of[plain].Size.X+10, tr.Of[atMost].Size.X, 0.001, "no wider than its max-content width and 10px")
}
