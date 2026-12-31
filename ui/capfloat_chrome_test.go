//go:build chrome

package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAFloatBesideADropCapAsInChrome puts a float in the second and third lines beside a drop
// cap and after them, to the cap's side and to the other.
func TestAFloatBesideADropCapAsInChrome(t *testing.T) {
	for _, line := range []string{
		"direction: ltr",
		"direction: rtl",
		"writing-mode: vertical-rl",
		"writing-mode: vertical-lr",
	} {
		for _, side := range []string{"left", "right"} {
			for _, size := range []string{"24px", "90px"} {
				t.Run(fmt.Sprintf("%s, %s, %s", line, side, size), func(t *testing.T) {
					d := usual.Document(css.CSS(`
						body { margin: 0; padding: 20px; }
						p { margin: 0 0 20px; width: 190px; height: 190px; font: 16px/20px Go; ` + line + ` }
						p::first-letter { initial-letter: 3; }
						b { width: ` + size + `; height: ` + size + `; float: ` + side + `; }
					`))
					for _, before := range []int{8, 12, 17} {
						words := []ui.Arg{ui.Text("Xe ")}
						for i := range 20 {
							if i == before {
								words = append(words, html.B())
							}
							words = append(words, html.Span(ui.Text("ab")), ui.Text(" "))
						}
						d.Body().Append(html.P(words...))
					}
					uichrome.MatchScaled(t, d, geom.V2(300, 700), 1)
				})
			}
		}
	}
}
