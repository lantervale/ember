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

// TestAFloatThatClearsAmongWordsAsInChrome has a float of each side and clear among the words
// of a line that stands beside a float of the left, of the right, or of both.
func TestAFloatThatClearsAmongWordsAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
		body { margin: 0; }
		p { margin: 0 0 60px; width: 300px; font: 16px/20px Go; }
		i, u { width: 40px; height: 12px; }
		i { float: left; }
		u { float: right; }
		b { width: 25px; height: 12px; }
	`))
	besides := [][]string{{"left"}, {"right"}, {"left", "right"}}
	for _, beside := range besides {
		for _, side := range []string{"left", "right"} {
			for _, clearing := range []string{"none", "left", "right", "both"} {
				line := []ui.Arg{}
				for _, of := range beside {
					if of == "left" {
						line = append(line, html.I())
					} else {
						line = append(line, html.U())
					}
				}

				float := html.B(css.Style("float: " + side + "; clear: " + clearing))
				line = append(line, ui.Text("ab "), float, ui.Text("ab"))
				d.Body().Append(html.P(line...))
			}
		}
	}

	uichrome.Match(t, d, geom.V2(600, 400))
}
