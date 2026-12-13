package layout //nolint:testpackage // white-box: builds box trees by hand

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

// Stretched flex lines share the free cross space in the 1/64 steps
// nearest equal shares, as near floats of a third of the container as a
// step lies, the last ending where the container ends (WPT
// css/css-flexbox/flex-lines/multi-line-wrap-with-column-reverse.html,
// whose reference is three floats 33.3333% wide).
func TestStretchedFlexLinesShareTheFreeSpaceEquallyAndEndWithTheContainer(t *testing.T) {
	item := func(h float32) *dom.Node {
		return el(dom.Div, func(st *style.Computed) {
			st.Display = style.Block
			st.Size = style.Size[style.Length]{Width: style.Px(20), Height: style.Px(h)}
		})
	}
	a, b, c := item(290), item(290), item(290)
	flex := el(dom.Div, func(st *style.Computed) {
		st.Display, st.Direction, st.Wrap = style.FlexDisplay, style.ColumnReverse, style.Wrap
		st.Size = style.Size[style.Length]{Height: style.Px(300)}
	}, a, b, c)
	tr := lay(el(dom.Div, block, flex), 800)
	third := float32(800) / 3
	for i, n := range []*dom.Node{a, b, c} {
		assert.InDelta(t, third*float32(i), tr.Of[n].Pos.X, float64(i)/128,
			"line %d starts within half a step a line before it of its third", i)
	}
	assert.Equal(t, float32(17067)/64, tr.Of[b].Pos.X, "the step nearest a third, not the one below")
}
