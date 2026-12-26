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

func TestCalcSizeItemsSizeIntrinsicGridTracksAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
.grid { display: grid; margin: 2px 0; justify-items: start; }
.auto { grid-template-columns: auto auto; }
.content { grid-template-columns: min-content max-content; }
span { background: #ddd; }
.pad { padding: 5px; border: 2px solid; }
`))
	for _, s := range []string{"calc-size(fit-content, size + 30px)", "calc-size(max-content, size * 2)",
		"calc-size(min-content, size + 10px)"} {
		for _, tracks := range []string{"auto", "content"} {
			d.Body().Append(html.Div(ui.Class("grid", tracks),
				html.Span(css.Style("width: "+s), ui.Text("Two words")),
				html.Span(ui.Class("pad"), css.Style("width: "+s), ui.Text("Two words")),
			))
		}
	}
	r := uichrome.Match(t, d, geom.V2(800, 800))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
