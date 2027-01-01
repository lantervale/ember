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

// TestAGridInAGridIsAsNarrowAsItsItemsMayBe has a side bar beside a page that is a grid too: the
// page is as wide as its column where its wide item says that it may shrink. The widths are
// Chrome's (#1980).
func TestAGridInAGridIsAsNarrowAsItsItemsMayBe(t *testing.T) {
	const column, content = 5000.0 / 6, 2000.0
	for _, c := range []struct {
		page, item, box string
		want            float64
	}{
		{"display: grid", "min-width: 1px", "", column},
		{"display: grid", "min-width: 0", "", column},
		{"display: grid", "overflow: hidden", "", column},
		{"display: grid", "min-width: 1px", "overflow: auto", column},
		{"display: grid", "", "", content},
		{"display: grid; grid-template-columns: minmax(0, 4fr) 1fr", "", "", column},
		{"display: grid; grid-template-columns: auto 1fr", "min-width: 1px", "", column},
		{"display: block", "min-width: 1px", "", content},
		{"display: flex", "min-width: 1px", "", content},
	} {
		page := html.Main(
			css.Style(c.page),
			html.Div(css.Style(c.item), html.Div(css.Style(c.box), html.Div(ui.Class("wide")))),
			html.Div(),
		)
		d := usual.Document(css.CSS(`
			body { margin: 0; }
			.outer { display: grid; width: 1000px; grid-template-columns: 1fr 5fr; }
			main { grid-template-columns: 4fr 1fr; }
			.wide { width: 2000px; height: 10px; }
		`))
		d.Body().Append(html.Div(ui.Class("outer"), html.Div(), page))

		d.Layout(geom.V2(1200, 800))

		assert.InDelta(t, c.want, d.BorderBox(page).W, 0.1, "%s | %s | %s", c.page, c.item, c.box)
	}
}
