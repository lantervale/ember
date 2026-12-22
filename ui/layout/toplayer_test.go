package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// topLayered is a dialog of the top layer, fixed 50×40 in the middle of
// the viewport, with a ::backdrop styled by backdrop.
func topLayered(backdrop func(*computed.Computed)) (*dom.Node, *dom.Node) {
	d := el(dom.Dialog, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Position = computed.FixedPosition
		st.Overlay = "auto"
		st.Size = computed.Size[computed.Length]{Width: computed.Px(50), Height: computed.Px(40)}
		st.Inset = computed.Sides[computed.Length]{Top: computed.Px(0), Right: computed.Px(0), Bottom: computed.Px(0),
			Left: computed.Px(0)}
		auto := computed.Length{Kind: computed.Auto}
		st.Margin = computed.Sides[computed.Length]{Top: auto, Right: auto, Bottom: auto, Left: auto}
	})
	bd := dom.NewGenerated(d, dom.Backdrop)
	st := computed.Initial()
	st.Display = computed.Block
	st.Overlay = "auto"
	backdrop(st)
	dom.Data(bd).Style = st
	dom.Data(d).Backdrop = bd

	return d, bd
}

// TestAnElementOfTheTopLayerIsLaidOutAgainstTheViewport puts a dialog of
// the top layer, its backdrop absolute, under a positioned and
// transformed parent: neither is its containing block, the viewport is.
func TestAnElementOfTheTopLayerIsLaidOutAgainstTheViewport(t *testing.T) {
	d, bd := topLayered(func(st *computed.Computed) {
		st.Position = computed.Absolute
		st.Inset.Top, st.Inset.Left = computed.Px(100), computed.Px(30)
		st.Size = computed.Size[computed.Length]{Width: computed.Px(20), Height: computed.Px(10)}
	})
	parent := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Position = computed.Relative
		st.Inset.Top, st.Inset.Left = computed.Px(200), computed.Px(150)
		st.Transform = []computed.TransformOp{{Kind: computed.Translate, X: computed.Px(7), Y: computed.Px(9)}}
	}, d)

	tr := lay(el(dom.Div, block, parent), 400)

	require.NotNil(t, tr.Of[bd], "the backdrop has a box")
	assert.Equal(t, geom.Rect{X: 175, Y: 280, W: 50, H: 40}, tr.Of[d].Rect(), "centred in the 400×600 viewport")
	assert.Equal(t, geom.Rect{X: 30, Y: 100, W: 20, H: 10}, tr.Of[bd].Rect(), "against the viewport, not the dialog")
}

func TestTheBrowsersBackdropCoversTheViewport(t *testing.T) {
	_, bd := topLayered(func(st *computed.Computed) {
		st.Position = computed.FixedPosition
		st.Inset = computed.Sides[computed.Length]{Top: computed.Px(0), Right: computed.Px(0), Bottom: computed.Px(0),
			Left: computed.Px(0)}
	})
	d := dom.Origin(bd)

	tr := lay(el(dom.Div, block, el(dom.Div, block, d)), 400)

	assert.Equal(t, geom.Rect{W: 400, H: 600}, tr.Of[bd].Rect())
}
