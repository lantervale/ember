package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// An item of a keyword minimum, min-width: min-content, contributes that minimum to the
// flexible tracks it spans, as one of a length does, where an auto minimum spanning them
// contributes nothing, as Chrome sizes WPT's grid-flex-track-intrinsic-sizes-003.
func TestAKeywordMinimumGrowsTheFlexibleTracksAnItemSpans(t *testing.T) {
	cases := []struct {
		tracks string
		want   string
	}{
		{tracks: "0fr 0fr", want: "50px 50px"},
		{tracks: "1fr 1fr", want: "50px 50px"},
		{tracks: "1fr 3fr", want: "25px 75px"},
	}
	for _, c := range cases {
		t.Run(c.tracks, func(t *testing.T) {
			content := html.Div(css.Style("width: 100px; height: 100px"))
			item := html.Div(
				css.Style("grid-column: span 2; grid-row: span 2; min-width: min-content; min-height: 100px"),
				content,
			)
			grid := html.Div(
				css.Style("display: grid; width: 60px; height: 60px; grid-template-columns: "+c.tracks+
					"; grid-template-rows: "+c.tracks),
				item,
			)
			d := usual.Document(ui.BrowserSheets())
			d.Body().Append(grid)
			d.Layout(geom.V2(800, 600))

			columns, _ := css.ComputedValue(d, grid, "grid-template-columns")
			rows, _ := css.ComputedValue(d, grid, "grid-template-rows")

			assert.Equal(t, c.want, columns)
			assert.Equal(t, c.want, rows)
		})
	}
}
