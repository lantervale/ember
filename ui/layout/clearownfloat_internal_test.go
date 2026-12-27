package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A cleared block clears the floats before it, not the one it starts with, which has yet
// to find its place.
func TestAClearedBlockStartingWithAFloatStaysBelowTheTextBeforeIt(t *testing.T) {
	t.Parallel()
	left := func(st *computed.Computed) {
		st.Display = computed.Block
		st.Float = computed.FloatLeft
		st.Size.Width = computed.Px(50)
		st.Size.Height = computed.Px(10)
	}
	cleared := func(st *computed.Computed) {
		st.Display = computed.Block
		st.Clear = computed.ClearBoth
	}
	first := el(dom.Div, block, el(dom.Div, left), blockOf(30, block))
	picture := el(dom.Div, left)
	second := el(dom.Div, cleared, picture, text("aa"))

	tr := lay(el(dom.Div, block, first, second), 200)

	assert.Equal(t, float32(30), tr.Of[second].Rect().Y)
	assert.Equal(t, float32(30), tr.Of[picture].Rect().Y)
}

// The float before it still moves with the margins, so clearing it places the block.
func TestABlockClearingAFloatThatMovesWithItsMarginsGoesBelowIt(t *testing.T) {
	t.Parallel()
	picture := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Float = computed.FloatLeft
		st.Size.Width = computed.Px(50)
		st.Size.Height = computed.Px(10)
	})
	cleared := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Clear = computed.ClearBoth
		st.Margin.Top = computed.Px(40)
	}, text("aa"))

	inner := el(dom.Div, block, picture, cleared)

	tr := lay(el(dom.Div, block, inner), 200)

	assert.Equal(t, float32(10), tr.Of[cleared].Rect().Y)
}
