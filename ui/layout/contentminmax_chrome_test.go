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

func TestContentKeywordMinAndMaxSizesLayOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
div { margin: 2px 0; background: #ddd; }
.pad { padding: 5px; border: 2px solid; }
`))
	for _, s := range []string{
		"width: 20px; min-width: max-content", "width: 20px; min-width: min-content",
		"width: 20px; min-width: fit-content", "max-width: min-content", "max-width: max-content",
		"max-width: fit-content",
		"width: 20px; min-width: calc-size(max-content, size + 10px)",
		"max-width: calc-size(min-content, size * 2)", "max-width: calc-size(fit-content, size + 5px)",
	} {
		d.Body().Append(
			html.Div(css.Style(s), ui.Text("Two words here")),
			html.Div(ui.Class("pad"), css.Style(s), ui.Text("Two words here")),
		)
	}
	r := uichrome.Match(t, d, geom.V2(800, 1000))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
