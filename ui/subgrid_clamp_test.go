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

// An item placed past a subgrid's last line is clamped into its last
// track before the items are placed, so the auto-placement finds the
// track taken and moves it on, as Chrome does; clamped after, two items
// would share a cell. Chrome's rows, from WPT's subgrid
// orthogonal-writing-mode-005.
func TestItemsPastASubgridAreClampedBeforeTheyArePlaced(t *testing.T) {
	sheet := css.CSS(`.grid {
	display: grid;
	grid-template-columns: repeat(4, 15px);
	grid-auto-rows: 8px;
}

.subgrid {
	display: grid;
	grid-template-columns: subgrid;
	grid-column: 1 / span 4;
	grid-auto-rows: 8px;
}`)
	doc := usual.Document(sheet)
	last := html.Div(css.Style("grid-column: 4"))
	past := html.Div(css.Style("grid-column: 5"))
	further := html.Div(css.Style("grid-column: 6"))
	subgrid := html.Div(
		ui.Class("subgrid"),
		last,
		past,
		further,
	)
	doc.Body().Append(html.Div(ui.Class("grid"), subgrid))

	doc.Layout(geom.V2(800, 600))

	top := doc.BorderBox(subgrid).Y
	for i, item := range []*ui.Node{last, past, further} {
		box := doc.BorderBox(item)
		assert.InDelta(t, 45, box.X-doc.BorderBox(subgrid).X, 0.01, "item %d's column", i+1)
		assert.InDelta(t, float32(8*i), box.Y-top, 0.01, "item %d's row", i+1)
	}
}
