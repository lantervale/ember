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

func TestAShrinkToFitBoxHoldingAPercentageInlineBlockShrinksAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
.float { float: left; clear: left; }
.inline { display: inline-block; }
.abs { position: absolute; top: 300px; left: 8px; }
.shrink { background: #ddd; margin: 2px 0; }
.half { display: inline-block; width: 50%; background: #bbb; }
.sized { display: inline-block; width: calc-size(auto, size * 0.5); background: #bbb; }
`))
	for _, kind := range []string{"float", "inline", "abs"} {
		for _, inner := range []string{"half", "sized"} {
			box := html.Div(ui.Class("shrink", kind),
				ui.Text("Some text "),
				html.Span(ui.Class(inner), ui.Text("Two words")),
				ui.Text(" after"),
			)
			d.Body().Append(html.Div(box))
		}
	}
	r := uichrome.Match(t, d, geom.V2(800, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
