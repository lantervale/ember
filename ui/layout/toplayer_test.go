package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

// topLayered is a dialog of the top layer, fixed 50×40 in the middle of
// the viewport, with a ::backdrop styled by backdrop.
func topLayered(backdrop func(*style.Computed)) (*dom.Node, *dom.Node) {
	d := el(dom.Dialog, func(st *style.Computed) {
		st.Display = style.Block
		st.Position = style.FixedPosition
		st.Overlay = "auto"
		st.Size = style.Size[style.Length]{Width: style.Px(50), Height: style.Px(40)}
		st.Inset = style.Sides[style.Length]{Top: style.Px(0), Right: style.Px(0), Bottom: style.Px(0), Left: style.Px(0)}
		auto := style.Length{Kind: style.Auto}
		st.Margin = style.Sides[style.Length]{Top: auto, Right: auto, Bottom: auto, Left: auto}
	})
	bd := dom.NewGenerated(d, dom.Backdrop)
	st := style.Initial()
	st.Display = style.Block
	st.Overlay = "auto"
	backdrop(&st)
	dom.Data(bd).Style = &st
	dom.Data(d).Backdrop = bd

	return d, bd
}

// TestAnElementOfTheTopLayerIsLaidOutAgainstTheViewport puts a dialog of
// the top layer, its backdrop absolute, under a positioned and
// transformed parent: neither is its containing block, the viewport is.
func TestAnElementOfTheTopLayerIsLaidOutAgainstTheViewport(t *testing.T) {
	d, bd := topLayered(func(st *style.Computed) {
		st.Position = style.Absolute
		st.Inset.Top, st.Inset.Left = style.Px(100), style.Px(30)
		st.Size = style.Size[style.Length]{Width: style.Px(20), Height: style.Px(10)}
	})
	parent := el(dom.Div, func(st *style.Computed) {
		st.Display = style.Block
		st.Position = style.Relative
		st.Inset.Top, st.Inset.Left = style.Px(200), style.Px(150)
		st.Transform = []style.TransformOp{{Kind: style.Translate, X: style.Px(7), Y: style.Px(9)}}
	}, d)

	tr := lay(el(dom.Div, block, parent), 400)

	require.NotNil(t, tr.Of[bd], "the backdrop has a box")
	assert.Equal(t, geom.Rect{X: 175, Y: 280, W: 50, H: 40}, tr.Of[d].Rect(), "centred in the 400×600 viewport")
	assert.Equal(t, geom.Rect{X: 30, Y: 100, W: 20, H: 10}, tr.Of[bd].Rect(), "against the viewport, not the dialog")
}

func TestTheBrowsersBackdropCoversTheViewport(t *testing.T) {
	_, bd := topLayered(func(st *style.Computed) {
		st.Position = style.FixedPosition
		st.Inset = style.Sides[style.Length]{Top: style.Px(0), Right: style.Px(0), Bottom: style.Px(0), Left: style.Px(0)}
	})
	d := dom.Origin(bd)

	tr := lay(el(dom.Div, block, el(dom.Div, block, d)), 400)

	assert.Equal(t, geom.Rect{W: 400, H: 600}, tr.Of[bd].Rect())
}
