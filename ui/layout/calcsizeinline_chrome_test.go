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

func TestCalcSizeWidthsOfInlineBlocksLayOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
span { display: inline-block; margin: 2px 0; background: #ddd; }
.pad { padding: 5px; border: 2px solid; }
.bb { box-sizing: border-box; }
`))
	for _, w := range []string{"auto", "calc-size(auto, size)", "calc-size(auto, size * 0.5)",
		"calc-size(auto, size + 20px)", "calc-size(fit-content, size * 2)", "calc-size(any, 30px)",
		"calc-size(stretch, size * 0.5)", "calc-size(min-content, size - 4px)", "calc-size(max-content, size + 10%)"} {
		d.Body().Append(html.Div(
			html.Span(css.Style("width: "+w), ui.Text("Two words")),
			html.Span(ui.Class("pad"), css.Style("width: "+w), ui.Text("Two words")),
			html.Span(ui.Class("pad", "bb"), css.Style("width: "+w), ui.Text("Two words")),
		))
	}
	r := uichrome.Match(t, d, geom.V2(800, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
