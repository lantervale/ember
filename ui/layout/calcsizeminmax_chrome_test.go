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

func TestCalcSizeMinAndMaxSizesLayOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
div { margin: 2px 0; background: #ddd; }
.pad { padding: 5px; border: 2px solid; }
.bb { box-sizing: border-box; }
`))
	for _, s := range []string{
		"width: 100px; min-width: calc-size(auto, size + 150px)",
		"width: 100px; min-width: calc-size(auto, size + 30%)",
		"max-width: calc-size(stretch, size * 0.5)",
		"max-width: calc-size(stretch, size - 40px)",
		"width: 50px; min-width: calc-size(stretch, size * 0.5)",
		"height: 10px; min-height: calc-size(auto, size + 40px)",
		"inline-size: 100px; min-inline-size: calc-size(auto, size + 150px)",
		"max-inline-size: calc-size(stretch, size * 0.5)",
	} {
		d.Body().Append(
			html.Div(css.Style(s), ui.Text("Two words")),
			html.Div(ui.Class("pad"), css.Style(s), ui.Text("Two words")),
			html.Div(ui.Class("pad", "bb"), css.Style(s), ui.Text("Two words")),
		)
	}
	r := uichrome.Match(t, d, geom.V2(800, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
