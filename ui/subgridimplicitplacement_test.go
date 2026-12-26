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

// Items of a subgrid placed past its tracks hold the cells they were written in while the
// auto-placement walks: an auto item after three in column 5 of a subgrid of four columns
// starts a new row in the first column, and the next item in column 5 joins that row, in the
// last track, as Chrome places WPT's placement-implicit-001.
func TestAnAutoItemOfASubgridWalksPastItsDefiniteItems(t *testing.T) {
	sheet := css.CSS(`.g { display: inline-grid; grid-auto-columns: 15px }
.s { display: grid; grid-template-columns: subgrid; grid-column: 3 / span 4; grid-auto-rows: 8px }`)
	x := func(style string) *ui.Node { return html.Div(css.Style(style)) }
	items := []*ui.Node{x("grid-column: 5"), x("grid-column: 5"), x("grid-column: 5"), x(""), x("grid-column: 5")}
	subgrid := html.Div(ui.Class("s"), items[0], items[1], items[2], items[3], items[4])
	d := usual.Document(sheet)
	d.Body().Append(html.Div(ui.Class("g"), subgrid))
	d.Layout(geom.V2(800, 600))

	want := []geom.Vec2{geom.V2(45, 0), geom.V2(45, 8), geom.V2(45, 16), geom.V2(0, 24), geom.V2(45, 24)}
	top, ok := d.BoxesOf(subgrid)
	require.True(t, ok)
	for i, item := range items {
		got, _ := d.BoxesOf(item)
		at := geom.V2(got.Border.X-top.Border.X, got.Border.Y-top.Border.Y)
		assert.Equal(t, want[i], at, "item %d", i)
	}
	assert.InDelta(t, 32, top.Border.H, 0.01, "four rows")
}

// Items past the tracks of a subgrid in both axes are taken into its last cell, where they
// overlap, as Chrome's do, and one past its columns alone walks its rows for a free cell:
// the placement ends in the last cell, with nowhere further to walk.
func TestItemsPastASubgridInBothAxesShareItsLastCell(t *testing.T) {
	sheet := css.CSS(`.g { display: inline-grid; grid-template-columns: 10px 10px; grid-template-rows: 10px 10px }
.s { display: grid; grid: subgrid / subgrid; grid-column: 1 / -1; grid-row: 1 / -1 }`)
	x := func(style string) *ui.Node { return html.Div(css.Style(style)) }
	past := "grid-column: 5; grid-row: 5"
	items := []*ui.Node{x(past), x(past), x("grid-column: 5"), x(""), x("")}
	subgrid := html.Div(ui.Class("s"), items[0], items[1], items[2], items[3], items[4])
	d := usual.Document(sheet)
	d.Body().Append(html.Div(ui.Class("g"), subgrid))
	d.Layout(geom.V2(800, 600))

	top, ok := d.BoxesOf(subgrid)
	require.True(t, ok)
	assert.InDelta(t, 20, top.Border.H, 0.01, "two rows, nothing past them")
	want := []geom.Vec2{geom.V2(10, 10), geom.V2(10, 10), geom.V2(10, 0)}
	for i, item := range items[:3] {
		got, _ := d.BoxesOf(item)
		assert.Equal(t, want[i], geom.V2(got.Border.X-top.Border.X, got.Border.Y-top.Border.Y), "item %d", i)
	}
}
