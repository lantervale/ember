package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// TestTracksAreSizedForWhatSpansThem holds the size of a grid, and of its first item, to what Chrome gives
// them: TestTracksAreSizedForWhatSpansThemAsInChrome asks it.
func TestTracksAreSizedForWhatSpansThem(t *testing.T) {
	tests := map[string]struct {
		grid, item, holds string
		size, first       geom.Vec2
	}{
		"a minimum shared by two rows, and the rest by the one of min-content": {
			grid:  "grid-template-rows: min-content minmax(auto, 80px)",
			item:  "min-height: 1px; margin: 7px; grid-row: span 2",
			holds: "width: 20px; height: 80px",
			size:  geom.V2(400, 166.5),
			first: geom.V2(386, 152.5),
		},
		"a row of a share of the height leaves the other less": {
			grid:  "grid-template-rows: minmax(auto, min-content) 20%",
			item:  "min-height: 1px",
			holds: "width: 20px; height: 40px",
			size:  geom.V2(400, 40),
			first: geom.V2(400, 32),
		},
		"a min-height is no height to take a share of": {
			grid:  "grid-template-rows: minmax(0, 1fr) 20%; min-height: 150px",
			item:  "min-height: 40px",
			holds: "width: 120px; height: 220px",
			size:  geom.V2(400, 220),
			first: geom.V2(400, 176),
		},
		"a column shares out a min-width": {
			grid:  "grid-template-columns: minmax(min-content, 1fr); width: min-content; min-width: 150px",
			holds: "width: 120px; height: 220px",
			size:  geom.V2(150, 220),
			first: geom.V2(150, 220),
		},
		"a column shares out a max-width": {
			grid:  "grid-template-columns: auto; width: max-content; max-width: 90px",
			item:  "min-width: 0",
			holds: "width: 120px; height: 220px",
			size:  geom.V2(90, 220),
			first: geom.V2(90, 220),
		},
		"a column of less than one fr leaves some of the width it gave": {
			grid:  "grid-template-columns: 0.5fr; width: max-content",
			item:  "min-width: 0",
			holds: "width: 120px; height: 80px",
			size:  geom.V2(60, 80),
			first: geom.V2(30, 80),
		},
		"two flexible columns are no wider than what spans them": {
			grid:  "grid-template-columns: 1fr minmax(0, 1fr); width: max-content",
			item:  "grid-column: span 2",
			holds: "width: 20px; height: 80px",
			size:  geom.V2(20, 80),
			first: geom.V2(20, 80),
		},
		"an item that scrolls asks for its padding": {
			grid:  "grid-template-columns: auto; width: min-content",
			item:  "overflow: hidden; padding: 6px",
			size:  geom.V2(12, 12),
			first: geom.V2(12, 12),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			d := usual.Document()
			held := html.Div(css.Style(tt.holds))
			item := html.Div(css.Style(tt.item), held)
			grid := html.Div(css.Style("display: grid; "+tt.grid), item)
			d.Body().Append(html.Div(css.Style("width: 400px"), grid))

			d.Layout(geom.V2(800, 600))

			const near = 0.02
			assert.InDelta(t, tt.size.X, d.BorderBox(grid).W, near, "the grid's width")
			assert.InDelta(t, tt.size.Y, d.BorderBox(grid).H, near, "the grid's height")
			assert.InDelta(t, tt.first.X, d.BorderBox(item).W, near, "the item's width")
			assert.InDelta(t, tt.first.Y, d.BorderBox(item).H, near, "the item's height")
		})
	}
}
