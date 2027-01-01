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

// TestWhatClearsAFloatStandsBesideAnotherAsInChrome has a float of each side, and a box that
// stands beside floats, clear a float that ends above one of the other side: with room beside
// that one and without, of a height and of none.
func TestWhatClearsAFloatStandsBesideAnotherAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
		body { margin: 0; }
		section { display: flow-root; width: 90px; height: 110px; }
		.tall { width: 36px; height: 36px; }
		.low { width: 31px; height: 21px; }
	`))
	kinds := []string{"float: left", "float: right", "display: flow-root"}
	for _, sides := range [][2]string{{"right", "left"}, {"left", "right"}} {
		for _, kind := range kinds {
			for _, clearing := range []string{"left", "right", "both", "none"} {
				for _, wide := range []string{"5px", "60px"} {
					for _, height := range []string{"30px", "0"} {
						d.Body().Append(html.Section(
							html.B(ui.Class("tall"), css.Style("float: "+sides[0])),
							html.B(ui.Class("low"), css.Style("float: "+sides[1])),
							html.Div(css.Style(kind+"; clear: "+clearing+"; width: "+wide+"; height: "+height)),
						))
					}
				}
			}
		}
	}

	uichrome.Match(t, d, geom.V2(400, 400))
}
