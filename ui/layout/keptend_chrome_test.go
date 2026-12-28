//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

// TestKeptSpacesAtALinesEndAlignAsInChrome holds where a line ending in spaces pre-wrap
// keeps stands, the last of its paragraph, before a forced break and before one it takes
// by itself, at each width it may break at. The words stand in elements of their own, to
// tell where the text is, or with the spaces after them, to tell what the spaces take.
func TestKeptSpacesAtALinesEndAlignAsInChrome(t *testing.T) {
	word := func(text string) *ui.Node {
		return html.Span(css.Style("background: #ddd"), ui.Text(text))
	}
	lines := map[string]func(style ui.Arg) *ui.Node{
		"after the word": func(style ui.Arg) *ui.Node {
			return html.P(style, word("ab"), ui.Text(" "), word("cd"), ui.Text("   "))
		},
		"with the word": func(style ui.Arg) *ui.Node {
			return html.P(style, word("ab "), word("cd   "))
		},
		"before a break": func(style ui.Arg) *ui.Node {
			return html.P(style, word("ab"), ui.Text("  \n  "), word("cd"), ui.Text(" \n"), word("ef  "))
		},
		"alone on a line": func(style ui.Arg) *ui.Node {
			return html.P(style, word("ab"), ui.Text("\n   \n"), word("cd"))
		},
		"spaces and a tab": func(style ui.Arg) *ui.Node {
			return html.P(style, word("ab"), ui.Text(" "), word("cd"), ui.Text(" \t"))
		},
	}
	aligned := map[string]string{
		"right":                 "text-align: right",
		"center":                "text-align: center",
		"justify":               "text-align: justify",
		"the last line spread":  "text-align: justify; text-align-last: justify",
		"right to left":         "direction: rtl",
		"right to left, left":   "direction: rtl; text-align: left",
		"right to left, center": "direction: rtl; text-align: center",
	}

	for name, line := range lines {
		for how, align := range aligned {
			if name == "spaces and a tab" && how == "the last line spread" {
				continue // Chrome widens the tab as well (docs/05-ui/10-missing.md)
			}
			t.Run(name+", "+how, func(t *testing.T) {
				d := page(squeezed(func(width string) *ui.Node {
					return line(css.Style("white-space: pre-wrap; tab-size: 30px; " + align + "; " + width))
				})...)
				r := uichrome.Match(t, d, geom.V2(800, 3000))
				t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			})
		}
	}
}
