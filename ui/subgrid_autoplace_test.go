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

// Items auto-placed in a subgrid walk the grid its items were written
// in, past its tracks, and are taken into them after: three items after
// one placed in column 5 and one in column -5 share the subgrid's last
// track in the second row, as Chrome places them.
func TestAutoItemsOfASubgridWalkPastItsTracks(t *testing.T) {
	sheet := css.CSS(`.g { display: grid; grid-template-columns: auto auto auto; gap: 10px; justify-content: start }
.s { display: grid; grid-template-columns: subgrid; grid-column: span 2 }
.x { width: 30px; height: 10px; box-sizing: content-box }`)
	x := func(style string) *ui.Node { return html.Div(ui.Class("x"), css.Style(style)) }
	items := []*ui.Node{x("grid-column: 5"), x("grid-column: -5"), x(""), x(""), x("")}
	subgrid := html.Div(ui.Class("s"), items[0], items[1], items[2], items[3], items[4])
	d := usual.Document(sheet)
	d.Body().Append(html.Div(ui.Class("g"), subgrid, x("")))
	d.Layout(geom.V2(800, 600))

	want := []geom.Vec2{geom.V2(40, 0), geom.V2(0, 10), geom.V2(40, 10), geom.V2(40, 10), geom.V2(40, 10)}
	top, ok := d.BoxesOf(subgrid)
	require.True(t, ok)
	for i, item := range items {
		got, _ := d.BoxesOf(item)
		at := geom.V2(got.Border.X-top.Border.X, got.Border.Y-top.Border.Y)
		assert.Equal(t, want[i], at, "item %d", i)
	}
	assert.InDelta(t, 20, top.Border.H, 0.01, "two rows")
}
