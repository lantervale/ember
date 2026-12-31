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

// TestADropCapAfterAFloatAsInChrome has a paragraph with a drop cap after a float: a short one,
// one as tall as the cap's raise, a tall one, and wide ones the cap finds no room beside. Its
// first word is short, or too long for the room beside the cap. Each line ends with a break,
// with more than 3 px left, for the wider letter of Chrome on Linux and Windows (capRoom).
func TestADropCapAfterAFloatAsInChrome(t *testing.T) {
	floats := []string{
		"display: none",
		"width: 22px; height: 10px",
		"width: 22px; height: 30px",
		"width: 22px; height: 70px",
		"width: 140px; height: 12px",
		"width: 140px; height: 60px",
	}
	modes := map[string]string{
		"left to right": "width: 176px",
		"right to left": "width: 176px; direction: rtl",
		"vertical":      "height: 176px; writing-mode: vertical-rl",
	}
	for mode, line := range modes {
		for _, letter := range []string{"3 1", "3 2", "2.5", "3", "1"} {
			t.Run(mode+", "+letter, func(t *testing.T) {
				d := usual.Document(css.CSS(`
					body { margin: 0; }
					section { display: flow-root; ` + line + `; margin: 0 0 10px; font: 16px/20px Go; }
					p { margin: 0; }
					p::first-letter { initial-letter: ` + letter + `; }
					i { float: inline-start; }
				`))
				for _, float := range floats {
					for _, first := range []string{"Xe ", "Xetraordinarilyfarandlong "} {
						words := []ui.Arg{ui.Text(first)}
						for range 6 {
							words = append(words, html.Span(ui.Text("ab")), html.Br())
						}
						d.Body().Append(html.Section(html.I(css.Style(float)), html.P(words...)))
					}
				}
				uichrome.MatchWithin(t, d, geom.V2(400, 4000), capRoom())
			})
		}
	}
}
