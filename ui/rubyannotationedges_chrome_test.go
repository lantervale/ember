//go:build chrome

package ui_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestTheEdgesOfAnAnnotationCountAsInChrome lays annotations out with margins, borders and
// padding across their line, some of them negative. They are under their bases, as Chrome lets
// one over its base reach into the line before (docs/05-ui/10-missing.md, Ruby).
func TestTheEdgesOfAnAnnotationCountAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
		body { margin: 0; padding: 20px; }
		div { font: 20px/24px Go; ruby-position: under; }
	`))
	for _, size := range []string{"10px", "20px"} {
		for _, edges := range []string{
			"",
			"padding: 0 6px",
			"margin-top: 11px",
			"margin-bottom: 11px",
			"margin: 4px 0 9px",
			"border-top: 1px solid",
			"padding-top: 5px; margin-top: -5px",
			"border-top: 1px solid; margin-top: -1px",
			"margin-top: -5px",
			"margin-bottom: -5px",
			"margin-top: 5px; margin-bottom: -5px",
			"margin-top: -5px; margin-bottom: 5px",
		} {
			annotation := html.Rt(
				css.Style("font-size: "+size+"; "+edges),
				ui.Text("ab"),
			)
			d.Body().Append(html.Div(html.Ruby(ui.Text("base"), annotation)))
		}
	}

	uichrome.MatchScaled(t, d, geom.V2(400, 1400), 1)
}
