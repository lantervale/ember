//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestCalcSizeCrossSizesOfFlexItemsLayOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
.row { display: flex; height: 120px; margin: 2px 0; }
.column { display: flex; flex-direction: column; width: 300px; margin: 2px 0; }
span { background: #ddd; }
.pad { padding: 5px; }
.border { border: 2px solid; }
.bb { box-sizing: border-box; }
`))
	classes := [][]string{{}, {"pad"}, {"border"}, {"pad", "border"}, {"pad", "border", "bb"}}
	for _, s := range []string{"calc-size(auto, size * 0.5)", "calc-size(auto, size - 20px)",
		"calc-size(stretch, size - 30px)", "calc-size(fit-content, size + 20px)", "calc-size(fit-content, size * 0.5)"} {
		row := html.Div(ui.Class("row"))
		column := html.Div(ui.Class("column"))
		for _, c := range classes {
			row.Append(html.Span(ui.Class(c...), css.Style("height: "+s), ui.Text("Two words")))
			column.Append(html.Span(ui.Class(c...), css.Style("width: "+s), ui.Text("Two words")))
		}
		d.Body().Append(row, column)
	}
	r := uichrome.Match(t, d, geom.V2(800, 1400))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
