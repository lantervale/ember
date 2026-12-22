package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestALeafMeasuredAtAKnownWidthWrapsInsideItsPadding(t *testing.T) {
	p := el(dom.P, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Padding.Left, st.Padding.Right = computed.Px(5), computed.Px(5)
	}, text("HH HHH"))
	col := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.FlexDisplay
		st.Direction = computed.Column
		st.Size.Width = computed.Px(60)
	}, p)
	tr := lay(el(dom.Div, block, col), 400)
	assert.Equal(t, float32(20), tr.Of[p].Size.Y, "its 60 points less 10 of padding hold one word a line")
	assert.Len(t, tr.Of[p].Children[0].Lines, 2)
}
