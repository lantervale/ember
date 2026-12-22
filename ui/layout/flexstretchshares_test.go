package layout //nolint:testpackage // white-box: builds box trees by hand

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// Stretched flex lines share the free cross space in the 1/64 steps
// nearest equal shares, as near floats of a third of the container as a
// step lies, the last ending where the container ends (WPT
// css/css-flexbox/flex-lines/multi-line-wrap-with-column-reverse.html,
// whose reference is three floats 33.3333% wide).
func TestStretchedFlexLinesShareTheFreeSpaceEquallyAndEndWithTheContainer(t *testing.T) {
	item := func(h float32) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.Block
			st.Size = computed.Size[computed.Length]{Width: computed.Px(20), Height: computed.Px(h)}
		})
	}
	a, b, c := item(290), item(290), item(290)
	flex := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Direction, st.Wrap = computed.FlexDisplay, computed.ColumnReverse, computed.Wrap
		st.Size = computed.Size[computed.Length]{Height: computed.Px(300)}
	}, a, b, c)
	tr := lay(el(dom.Div, block, flex), 800)
	third := float32(800) / 3
	for i, n := range []*dom.Node{a, b, c} {
		assert.InDelta(t, third*float32(i), tr.Of[n].Pos.X, float64(i)/128,
			"line %d starts within half a step a line before it of its third", i)
	}
	assert.Equal(t, float32(17067)/64, tr.Of[b].Pos.X, "the step nearest a third, not the one below")
}
