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

// TestVerticalTextIsAsTallAsItsKeywordAsInChrome has vertical text as tall as all its words
// or as its longest one, in parents tall enough for its line, too low for it, and of no
// height. No item shrinks: this is about the height asked for.
func TestVerticalTextIsAsTallAsItsKeywordAsInChrome(t *testing.T) {
	parents := map[string]string{
		"block":  "display: block",
		"flex":   "display: flex; align-items: start",
		"column": "display: flex; flex-direction: column",
		"grid":   "display: grid; align-items: start",
	}
	kinds := []string{"", "float: left", "display: inline-block", "position: absolute"}
	for name, parent := range parents {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				section { ` + parent + `; position: relative; }
				p { margin: 0; writing-mode: vertical-rl; font: 16px/20px Go; flex-shrink: 0; }
			`))
			for _, room := range []string{"height: 300px", "height: 90px", ""} {
				for _, height := range []string{"max-content", "min-content"} {
					for _, kind := range kinds {
						text := html.P(
							css.Style("height: "+height+"; "+kind),
							html.Span(ui.Text("words that")),
							html.Br(),
							html.Span(ui.Text("go on for long")),
						)
						d.Body().Append(html.Section(css.Style(room), text))
					}
				}
			}
			uichrome.Match(t, d, geom.V2(600, 100))
		})
	}
}
