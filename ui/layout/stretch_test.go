package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestStretchFillsTheContainingBlockLessTheMargins(t *testing.T) {
	stretched := func(st *computed.Computed) {
		st.Size = computed.Size[computed.Length]{Width: computed.Length{Kind: computed.Stretch},
			Height: computed.Length{Kind: computed.Stretch}}
		st.Margin = computed.Sides[computed.Length]{Left: computed.Px(10), Right: computed.Px(5), Top: computed.Px(3),
			Bottom: computed.Px(2)}
	}
	ib := el(dom.Span, func(st *computed.Computed) { stretched(st); st.Display = computed.InlineBlock }, text("HH"))
	b := el(dom.Div, func(st *computed.Computed) { stretched(st); st.Display = computed.Block })
	tr := lay(el(dom.Div, func(st *computed.Computed) { block(st); width(100)(st); st.Size.Height = computed.Px(50) },
		el(dom.Div, block, ib), b), 200)
	assert.Equal(t, float32(85), tr.Of[ib].Size.X, "an inline block as wide as its line less its margins")
	assert.Equal(t, float32(85), tr.Of[b].Size.X)
	assert.Equal(t, float32(45), tr.Of[b].Size.Y, "a block as tall as its containing block less its margins")
}

func TestStretchLimitsAndFlexBasesFillTheContainingBlockLessTheMargins(t *testing.T) {
	margins := func(st *computed.Computed) {
		st.Margin = computed.Sides[computed.Length]{Left: computed.Px(10), Right: computed.Px(5)}
	}
	least := el(dom.Div, func(st *computed.Computed) {
		block(st)
		margins(st)
		width(20)(st)
		st.MinSize.Width = computed.Length{Kind: computed.Stretch}
	})
	most := el(dom.Div, func(st *computed.Computed) {
		block(st)
		margins(st)
		width(900)(st)
		st.MaxSize.Width = computed.Length{Kind: computed.Stretch}
	})
	item := el(dom.Div, func(st *computed.Computed) {
		block(st)
		margins(st)
		st.Basis = computed.Length{Kind: computed.Stretch}
	})
	tr := lay(el(dom.Div, func(st *computed.Computed) { block(st); width(100)(st) }, least, most,
		el(dom.Div, func(st *computed.Computed) { st.Display = computed.FlexDisplay; width(100)(st) }, item)), 200)
	assert.Equal(t, float32(85), tr.Of[least].Size.X, "min-width: stretch")
	assert.Equal(t, float32(85), tr.Of[most].Size.X, "max-width: stretch")
	assert.Equal(t, float32(85), tr.Of[item].Size.X, "flex-basis: stretch")
}
