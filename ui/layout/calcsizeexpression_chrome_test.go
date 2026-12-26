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

func TestCalcSizeOfMathFunctionsOfSizeLaysOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
div { margin: 2px 0; background: #ddd; }
.float { float: left; clear: left; }
.pad { padding: 5px; border: 2px solid; }
`))
	calculations := []string{"min(size, 100px)", "max(size, 300px)", "clamp(50px, size * 0.5, 200px)",
		"calc(min(size, 150px) + 10px)", "max(size - 600px, 40px)", "min(size * 2, 80%)"}
	for _, c := range calculations {
		for _, s := range []string{"width: calc-size(auto, " + c + ")", "width: calc-size(fit-content, " + c + ")",
			"height: calc-size(auto, " + c + ")"} {
			d.Body().Append(
				html.Div(css.Style(s), ui.Text("Two words and some more of them")),
				html.Div(ui.Class("pad"), css.Style(s), ui.Text("Two words and some more of them")),
				html.Div(ui.Class("float"), css.Style(s), ui.Text("Two words")),
			)
		}
	}
	r := uichrome.Match(t, d, geom.V2(800, 3000))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
