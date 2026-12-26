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

func TestCalcSizeSizesOfFlexItemsLayOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
.row { display: flex; margin: 2px 0; }
.column { display: flex; flex-direction: column; height: 200px; margin: 2px 0; }
span { background: #ddd; flex-shrink: 0; }
.pad { padding: 5px; border: 2px solid; }
.bb { box-sizing: border-box; }
`))
	for _, s := range []string{
		"width: calc-size(auto, size + 20px)", "width: calc-size(fit-content, size * 2)",
		"width: calc-size(max-content, size + 10%)", "width: calc-size(any, 30px)",
		"flex-basis: calc-size(max-content, size * 2)",
	} {
		d.Body().Append(html.Div(ui.Class("row"),
			html.Span(css.Style(s), ui.Text("Two words")),
			html.Span(ui.Class("pad"), css.Style(s), ui.Text("Two words")),
			html.Span(ui.Class("pad", "bb"), css.Style(s), ui.Text("Two words")),
		))
	}
	for _, s := range []string{"height: calc-size(auto, size + 20px)", "flex-basis: calc-size(max-content, size * 2)"} {
		d.Body().Append(html.Div(ui.Class("column"),
			html.Span(css.Style(s), ui.Text("Two words")),
			html.Span(ui.Class("pad"), css.Style(s), ui.Text("Two words")),
		))
	}
	r := uichrome.Match(t, d, geom.V2(800, 1000))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
