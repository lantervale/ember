package layout //nolint:testpackage // white-box: builds box trees by hand

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestACentredFlexItemStandsOnAWholeLayoutUnit(t *testing.T) {
	const unit = float32(1) / 64

	sized := func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Width = computed.Px(20)
		st.Size.Height = computed.Px(20)
	}
	cases := map[string]struct {
		container func(*computed.Computed)
		item      func(*computed.Computed)
	}{
		"justify-content": {
			container: func(st *computed.Computed) { st.JustifyContent = computed.AlignCenter },
		},
		"align-items": {
			container: func(st *computed.Computed) {
				st.Direction = computed.Column
				st.AlignItems = computed.AlignCenter
			},
		},
		"auto margins": {
			container: func(st *computed.Computed) { st.Direction = computed.Column },
			item: func(st *computed.Computed) {
				st.Margin.Left = computed.Length{Kind: computed.Auto}
				st.Margin.Right = computed.Length{Kind: computed.Auto}
			},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			item := el(dom.Div, func(st *computed.Computed) {
				sized(st)
				if c.item != nil {
					c.item(st)
				}
			})
			flex := el(dom.Div, func(st *computed.Computed) {
				st.Display = computed.FlexDisplay
				st.Size.Width = computed.Px(50 + 3*unit)
				c.container(st)
			}, item)

			tr := lay(el(dom.Div, block, flex), 200)

			assert.InDelta(t, 15+unit, tr.Of[item].Pos.X, 0, "half of 30 and 3 units, cut to the unit")
		})
	}
}
