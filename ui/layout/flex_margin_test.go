package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// A flex item's negative margins may make its outer size negative: a flex
// container sizing itself to its items adds them as they are, as block
// flow does, rather than flooring the item's outer size at zero.
func TestAFlexContainerSumsAnItemWhoseMarginsOutweighItsSize(t *testing.T) {
	tall := func(h float32, top, bottom float32) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.Block
			st.Size = computed.Size[computed.Length]{Width: computed.Px(40), Height: computed.Px(h)}
			st.Margin = computed.Sides[computed.Length]{Top: computed.Px(top), Right: computed.Px(0),
				Bottom: computed.Px(bottom),
				Left:   computed.Px(0)}
		})
	}
	for _, c := range []struct {
		name      string
		direction computed.FlexDirection
		display   computed.Display
	}{
		{"flex column", computed.Column, computed.FlexDisplay},
		{"block flow", computed.Row, computed.Block},
	} {
		plate, row := tall(16, -24, 5), tall(16, 0, 0)
		panel := el(dom.Div, func(st *computed.Computed) {
			st.Display = c.display
			st.Direction = c.direction
			st.AlignItems = computed.AlignCenter
			st.Padding = computed.Sides[computed.Length]{Top: computed.Px(30), Right: computed.Px(8), Bottom: computed.Px(1),
				Left: computed.Px(8)}
		}, plate, row)
		centring := el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.FlexDisplay
			st.AlignItems = computed.AlignCenter
			st.Size = computed.Size[computed.Length]{Width: computed.Px(300), Height: computed.Px(300)}
		}, panel)
		tr := lay(el(dom.Div, block, centring), 400)
		assert.Equal(t, float32(30+(-24+16+5)+16+1), tr.Of[panel].Size.Y, "%s: the panel fits its items", c.name)
		bottom := tr.Of[panel].Size.Y - (tr.Of[row].Pos.Y + tr.Of[row].Size.Y)
		assert.Equal(t, float32(1), bottom, "%s: the last item ends the padding above the bottom", c.name)
	}
}
