package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestAnAspectRatioItemsCrossSizeFollowsItsFlexedMainSize(t *testing.T) {
	for _, c := range []struct {
		name      string
		item, row func(*computed.Computed)
		want      geom.Vec2
	}{
		{"shrunk in a row",
			func(st *computed.Computed) {
				st.Size.Width = computed.Px(40)
				st.MinSize.Width = computed.Px(32)
				st.Shrink = 1
			},
			func(st *computed.Computed) { st.Size.Width = computed.Px(32) }, geom.V2(32, 32)},
		{"grown in a row", func(st *computed.Computed) { st.Size.Width = computed.Px(20); st.Grow = 1 },
			func(st *computed.Computed) { st.Size.Width = computed.Px(120) }, geom.V2(120, 120)},
		{"shrunk in a column", func(st *computed.Computed) {
			st.Size.Height = computed.Px(40)
			st.MinSize.Height = computed.Px(32)
			st.Shrink = 1
		},
			func(st *computed.Computed) { st.Direction = computed.Column; st.Size.Height = computed.Px(32) }, geom.V2(32, 32)},
	} {
		t.Run(c.name, func(t *testing.T) {
			item := el(dom.Div, func(st *computed.Computed) {
				st.Display = computed.Block
				st.AspectRatio = computed.Ratio{W: 1, H: 1}
				c.item(st)
			})
			row := el(dom.Div, func(st *computed.Computed) {
				st.Display = computed.FlexDisplay
				st.AlignItems = computed.AlignFlexStart
				c.row(st)
			}, item)
			tr := lay(el(dom.Div, block, row), 400)
			assert.Equal(t, c.want, tr.Of[item].Size)
		})
	}
}
