package layout //nolint:testpackage // tests calc-size() heights of positioned boxes on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestCalcSizeWorksOnAPositionedBoxsHeight(t *testing.T) {
	auto := computed.Length{Kind: computed.Auto}
	between := computed.Sides[computed.Length]{Top: computed.Px(0), Right: auto, Bottom: computed.Px(0),
		Left: computed.Px(0)}
	half := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Position, st.Inset = computed.Block, computed.Absolute, between
		st.Size.Height = computed.Length{Kind: computed.Auto, Sized: true, Scale: 0.5}
	}, text("HH"))
	cb := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Position, st.Size.Height = computed.Block, computed.Relative, computed.Px(200)
	}, half)
	tr := lay(el(dom.Div, block, cb), 400)

	assert.InDelta(t, 100, tr.Of[half].Size.Y, 0.001, "half the room between its insets")
}
