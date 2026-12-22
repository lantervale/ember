package layout //nolint:testpackage // tests calc-size() heights on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestACalcSizeOfAPercentageBasisInAnAutoHeightIsItsContents(t *testing.T) {
	percent := el(dom.Div, func(st *computed.Computed) {
		block(st)
		st.Size.Height = computed.Length{Kind: computed.Fixed, Sized: true, Percent: 31, IsPercent: true}
	}, text("HH"))
	tr := lay(el(dom.Div, block, percent), 200)

	assert.InDelta(t, 10, tr.Of[percent].Size.Y, 0.001, "31% of no height is auto: the line")
}
