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

func TestCalcSizeSizesOfGridItemsLayOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
.grid { display: grid; grid-template-columns: 300px 200px; grid-auto-rows: 80px; margin: 2px 0; }
span { background: #ddd; }
.pad { padding: 5px; border: 2px solid; }
.bb { box-sizing: border-box; }
`))
	for _, s := range []string{
		"width: calc-size(auto, size * 0.5)", "width: calc-size(stretch, size - 20px)",
		"width: calc-size(fit-content, size + 20px)", "width: calc-size(max-content, size * 2)",
		"height: calc-size(auto, size * 0.5)", "height: calc-size(fit-content, size + 10px)",
	} {
		d.Body().Append(html.Div(ui.Class("grid"),
			html.Span(css.Style(s), ui.Text("Two words")),
			html.Span(ui.Class("pad"), css.Style(s), ui.Text("Two words")),
			html.Span(ui.Class("pad", "bb"), css.Style(s), ui.Text("Two words")),
		))
	}
	r := uichrome.Match(t, d, geom.V2(800, 1200))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
