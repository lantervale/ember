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

func TestCalcSizeLogicalSizesLayOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
div { margin: 2px 0; background: #ddd; }
.vertical { writing-mode: vertical-rl; height: 200px; }
.pad { padding: 5px; border: 2px solid; }
`))
	for _, s := range []string{
		"inline-size: calc-size(auto, size * 0.5)", "block-size: calc-size(auto, size + 20px)",
	} {
		d.Body().Append(
			html.Div(css.Style(s), ui.Text("Two words")),
			html.Div(ui.Class("pad"), css.Style(s), ui.Text("Two words")),
			html.Div(ui.Class("vertical"), html.Div(css.Style(s), ui.Text("Two words"))),
		)
	}
	r := uichrome.Match(t, d, geom.V2(800, 1400))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
