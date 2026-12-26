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

func TestCalcSizeOfAContentFlexBasisLaysOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
.row { display: flex; margin: 2px 0; }
.column { display: flex; flex-direction: column; height: 200px; margin: 2px 0; }
span { background: #ddd; flex-shrink: 0; }
.pad { padding: 5px; border: 2px solid; }
.bb { box-sizing: border-box; }
`))
	for _, s := range []string{"calc-size(content, size + 15px)", "calc-size(content, size * 2)",
		"calc-size(content, size - 10px)"} {
		row := html.Div(ui.Class("row"))
		column := html.Div(ui.Class("column"))
		for _, c := range [][]string{{}, {"pad"}, {"pad", "bb"}} {
			row.Append(html.Span(ui.Class(c...), css.Style("flex-basis: "+s), ui.Text("Two words")))
			column.Append(html.Span(ui.Class(c...), css.Style("flex-basis: "+s), ui.Text("Two words")))
		}
		d.Body().Append(row, column)
	}
	r := uichrome.Match(t, d, geom.V2(800, 1000))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
