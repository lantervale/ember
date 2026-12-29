package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAGridGivesAPictureItsShareOfTheRoom sets an svg of 100 by 40 in grids that take their width
// from what they hold, in a room of 20 points: a grid is as wide as the room, as in Chrome.
func TestAGridGivesAPictureItsShareOfTheRoom(t *testing.T) {
	for _, columns := range []string{"none", "1fr"} {
		for size, drawn := range map[string]float64{"width: 100%": 20, "width: 50%": 10, "max-width: 100%": 20} {
			d := usual.Document()
			picture := html.Svg("", ui.Attr("width", "100"), ui.Attr("height", "40"), css.Style(size))
			grid := html.Div(css.Style("display: inline-grid; grid-template-columns: "+columns), picture)
			d.Body().Append(html.Div(css.Style("width: 20px"), grid))

			d.Layout(geom.V2(400, 300))

			assert.InDelta(t, 20, d.BorderBox(grid).W, 0.01, "the grid, %s | %s", columns, size)
			assert.InDelta(t, drawn, d.BorderBox(picture).W, 0.01, "the picture, %s | %s", columns, size)
		}
	}
}

// TestAnSvgIsNoSmallestSizeOfItsGrid sets an svg of 300 points in a grid in a room of 20: the grid
// keeps to the room, and the svg overflows it, as in Chrome.
func TestAnSvgIsNoSmallestSizeOfItsGrid(t *testing.T) {
	d := usual.Document()
	picture := html.Svg("")
	grid := html.Div(css.Style("display: inline-grid"), picture)
	d.Body().Append(html.Div(css.Style("width: 20px"), grid))

	d.Layout(geom.V2(400, 300))

	assert.InDelta(t, 20, d.BorderBox(grid).W, 0.01)
	assert.InDelta(t, 300, d.BorderBox(picture).W, 0.01)
}
