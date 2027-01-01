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

// TestATrimTakesTheRaiseOfADropCapAsInChrome has drop caps raised, standing on the first line
// and sunk, in a paragraph whose first line is trimmed, by its own text-box or by that of the
// block round it, with room beside the cap and without.
func TestATrimTakesTheRaiseOfADropCapAsInChrome(t *testing.T) {
	for _, lines := range []string{"18px", "36px"} {
		for _, trimming := range []string{"p", "section"} {
			t.Run(trimming+" "+lines, func(t *testing.T) {
				d := usual.Document(css.CSS(`
					body { margin: 0; }
					section { margin-bottom: 90px; width: 160px; font: 16px/` + lines + ` Go; }
					p { margin: 0; }
					` + trimming + ` { text-box: trim-start cap alphabetic; }
					.a::first-letter { initial-letter: 4 1; }
					.b::first-letter { initial-letter: 3 1; }
					.c::first-letter { initial-letter: 3 2; }
					.d::first-letter { initial-letter: 1; }
					.e::first-letter { initial-letter: 3; }
				`))
				for _, letter := range []string{"a", "b", "c", "d", "e"} {
					for _, indent := range []string{"0", "90px"} {
						text := html.P(
							ui.Class(letter),
							css.Style("text-indent: "+indent),
							ui.Text("Xe "),
							html.Span(ui.Text("text")),
							html.Br(),
							html.Span(ui.Text("of some")),
							html.Br(),
							html.Span(ui.Text("words")),
							html.Br(),
							html.Span(ui.Text("go on")),
						)
						after := html.P(ui.Text("after"))
						d.Body().Append(html.Section(text, after))
					}
				}
				uichrome.MatchWithin(t, d, geom.V2(600, 400), capRoom())
			})
		}
	}
}
