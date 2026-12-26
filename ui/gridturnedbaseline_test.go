package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// An item of vertical-rl in a horizontal grid's column, its blocks flowing against the
// column, aligns its first baseline as the column's last, as Chrome does in WPT's
// baseline-alignment-affects-intrinsic-size-001: alone there, it falls back to the
// column's end, and leaves the first-baseline items at its start.
func TestAVerticalRLItemAlignsItsFirstBaselineAsItsColumnsLast(t *testing.T) {
	wide := html.Div(css.Style("width: 100px; height: 10px"))
	turned := html.Div(
		css.Style("writing-mode: vertical-rl; width: 30px; font-size: 20px"),
		ui.Text("X"),
	)
	grid := html.Div(
		css.Style("display: grid; float: left; justify-items: baseline"),
		wide,
		turned,
	)
	d := usual.Document(ui.BrowserSheets())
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

// An item whose percentage width its intrinsic column depends on aligns on no baseline
// there, as Chrome's in WPT's grid-self-baseline-not-applied-if-sizing-cyclic-dependency-001:
// turned or not, it falls back to its column's start.
func TestACyclicWidthItemAlignsOnNoBaselineInItsColumn(t *testing.T) {
	sized := html.Div(css.Style("writing-mode: vertical-rl; width: 50px; grid-row: 1"))
	cyclic := html.Div(css.Style("writing-mode: vertical-rl; width: 200%; grid-row: 2"))
	grid := html.Div(
		css.Style("display: grid; float: left; grid-template-rows: 100px 100px; justify-items: baseline"),
		sized,
		cyclic,
	)
	d := usual.Document(ui.BrowserSheets())
	d.Body().Append(grid)
	d.Layout(geom.V2(800, 600))

	g, ok := d.BoxesOf(grid)
	require.True(t, ok)
	c, ok := d.BoxesOf(cyclic)
	require.True(t, ok)
	assert.InDelta(t, 0, c.Border.X-g.Border.X, 0.01)
	assert.InDelta(t, 100, c.Border.W, 0.01)
}
