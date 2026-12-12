package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

// An item of vertical-rl in a horizontal grid's column, its blocks flowing against the
// column, aligns its first baseline as the column's last, as Chrome does in WPT's
// baseline-alignment-affects-intrinsic-size-001: alone there, it falls back to the
// column's end, and leaves the first-baseline items at its start.
func TestAVerticalRLItemAlignsItsFirstBaselineAsItsColumnsLast(t *testing.T) {
	wide := ui.Div(ui.Style("width: 100px; height: 10px"))
	turned := ui.Div(
		ui.Style("writing-mode: vertical-rl; width: 30px; font-size: 20px"),
		ui.Text("X"),
	)
	grid := ui.Div(
		ui.Style("display: grid; float: left; justify-items: baseline"),
		wide,
		turned,
	)
	d := ui.NewDocument(ui.BrowserSheets())
	d.Body().Append(grid)
	d.Layout(geom.V2(800, 600))

	g, ok := d.BoxesOf(grid)
	require.True(t, ok)
	w, ok := d.BoxesOf(wide)
	require.True(t, ok)
	r, ok := d.BoxesOf(turned)
	require.True(t, ok)
	assert.InDelta(t, 0, w.Border.X-g.Border.X, 0.01)
	assert.InDelta(t, g.Border.X+g.Border.W, r.Border.X+r.Border.W, 0.01)
}
