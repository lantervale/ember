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

func TestCalcSizeHeightsOfPositionedBoxesLayOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
.cb { position: relative; height: 200px; margin: 2px 0; }
span { position: absolute; left: 0; background: #ddd; }
.pad { padding: 5px; border: 2px solid; }
.bb { box-sizing: border-box; }
.between { top: 0; bottom: 0; }
`))
	for _, s := range []string{"calc-size(auto, size * 0.5)", "calc-size(fit-content, size + 20px)",
		"calc-size(stretch, size - 30px)", "calc-size(max-content, size * 2)"} {
		for _, between := range []bool{false, true} {
			cb := html.Div(ui.Class("cb"))
			for i, c := range [][]string{{}, {"pad"}, {"pad", "bb"}} {
				classes := c
				if between {
					classes = append(classes, "between")
				}
				left := []string{"0", "120px", "240px"}[i]
				cb.Append(html.Span(ui.Class(classes...), css.Style("height: "+s+"; left: "+left), ui.Text("Two words")))
			}
			d.Body().Append(cb)
		}
	}
	r := uichrome.Match(t, d, geom.V2(800, 1800))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
