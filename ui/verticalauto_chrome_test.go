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

// TestVerticalTextBreaksAtTheHeightOfItsParentAsInChrome has vertical text of no height of its
// own, longer than the window is high, in parents lower and higher than the window and of no
// height, with margins over and under it, a
// min-height, a max-height, and none of them.
func TestVerticalTextBreaksAtTheHeightOfItsParentAsInChrome(t *testing.T) {
	parents := map[string]string{
		"block":   "display: block",
		"flex":    "display: flex; align-items: start",
		"stretch": "display: flex",
		"cell":    "display: inline-block",
	}
	kinds := []string{
		"",
		"float: left",
		"display: inline-block",
		"position: absolute",
		"margin: 20px 0",
		"margin: 20px 0; float: left",
		"margin: 20px 0; display: inline-block",
		"min-height: 250px; float: left",
		"max-height: 70px; float: left",
	}
	for name, parent := range parents {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				div { height: 700px; }
				section { ` + parent + `; position: relative; }
				p { margin: 0; writing-mode: vertical-rl; font: 16px/20px Go; flex-shrink: 0; }
			`))
			for _, room := range []string{"height: 300px", "height: 100px", ""} {
				for _, height := range []string{"fit-content", "auto"} {
					for _, kind := range kinds {
						text := html.P(
							css.Style("height: "+height+"; "+kind),
							html.Span(ui.Text("words that go on for so long that nothing holds them")),
						)
						d.Body().Append(html.Div(html.Section(css.Style(room), text)))
					}
				}
			}
			uichrome.Match(t, d, geom.V2(600, 200))
		})
	}
}
