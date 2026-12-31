//go:build chrome

package ui_test

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestWordsBesideADropCapWithAMarginAsInChrome lays words out beside drop caps with a margin of
// their own on the side the lines start from, each word a box to compare.
func TestWordsBesideADropCapWithAMarginAsInChrome(t *testing.T) {
	margins := map[string][]string{
		"": {
			"margin-top: 5px",
			"margin-top: -5px",
			"margin-top: 20px",
			"margin-top: 10%",
			"margin-top: -30px",
		},
		"direction: rtl":            {"margin-top: 5px", "margin-top: -30px"},
		"writing-mode: vertical-rl": {"margin-right: 5px", "margin-right: -30px"},
		"writing-mode: vertical-lr": {"margin-left: 5px", "margin-left: -30px"},
	}
	for line, moved := range margins {
		for _, margin := range moved {
			for _, letter := range []string{"3", "3 2", "2 1"} {
				if letter == "2 1" && strings.HasSuffix(margin, "-30px") {
					continue // docs/05-ui/10-missing.md, Decorations, strokes and drop caps
				}
				t.Run(line+", "+margin+", "+letter, func(t *testing.T) {
					d := usual.Document(css.CSS(`
						body { margin: 0; padding: 40px; }
						p { width: 130px; height: 150px; margin: 0; font: 16px/20px Go; ` + line + ` }
						p::first-letter { initial-letter: ` + letter + `; ` + margin + ` }
					`))
					words := []ui.Arg{ui.Text("X ")}
					for range 40 {
						words = append(words, html.Span(ui.Text("ab")), ui.Text(" "))
					}
					d.Body().Append(html.P(words...))
					uichrome.MatchWithin(t, d, geom.V2(400, 400), capRoom())
				})
			}
		}
	}
}
