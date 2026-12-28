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

// TestNoBreakSpacesOfAJustifiedLineGrowAsInChrome holds each word of justified lines to
// Chrome's place, where no-break spaces stand among the others, at each width the lines
// may break at.
func TestNoBreakSpacesOfAJustifiedLineGrowAsInChrome(t *testing.T) {
	const nbsp = "\u00a0"
	word := func(text string) *ui.Node {
		return html.Span(css.Style("background: #ddd"), ui.Text(text))
	}
	texts := map[string]func(style ui.Arg) *ui.Node{
		"between words": func(style ui.Arg) *ui.Node {
			return html.P(style, word("ten"), ui.Text(nbsp), word("km"), ui.Text(" to "), word("the"),
				ui.Text(nbsp), word("old"), ui.Text(" "), word("gate"), ui.Text(" and back"))
		},
		"beside a space": func(style ui.Arg) *ui.Node {
			return html.P(style, word("ab"), ui.Text(" "+nbsp), word("cd"), ui.Text(nbsp+" "), word("ef"),
				ui.Text(" gh ij kl mn"))
		},
		"two together": func(style ui.Arg) *ui.Node {
			return html.P(style, word("ab"), ui.Text(nbsp+nbsp), word("cd"), ui.Text(" "), word("ef"),
				ui.Text(" gh ij kl mn"))
		},
		"at the ends of a line": func(style ui.Arg) *ui.Node {
			return html.P(style, ui.Text(nbsp), word("ab"), ui.Text(" "), word("cd"), ui.Text(nbsp+" "),
				word("ef"), ui.Text(" gh ij kl mn"+nbsp))
		},
		"no other space": func(style ui.Arg) *ui.Node {
			return html.P(style, word("ab"), ui.Text(nbsp), word("cd"), html.Br(), word("ef"), ui.Text(nbsp),
				word("gh"))
		},
		"in one text": func(style ui.Arg) *ui.Node {
			return html.P(style, word("ab"+nbsp+"cd ef"), ui.Text(" gh"+nbsp+"ij kl "), word("mn"+nbsp+"op"))
		},
	}
	styles := map[string]string{
		"justify":        "text-align: justify",
		"every line":     "text-align: justify; text-align-last: justify",
		"kept spaces":    "text-align: justify; white-space: pre-wrap",
		"right to left":  "text-align: justify; direction: rtl",
		"no text spread": "text-align: justify; text-justify: none",
	}

	// the gaps of docs/05-ui/10-missing.md
	missing := map[string]bool{
		"at the ends of a line, right to left": true,
		"beside a space, right to left":        true,
		"in one text, kept spaces":             true,
	}

	for name, text := range texts {
		for how, style := range styles {
			if missing[name+", "+how] {
				continue
			}
			t.Run(name+", "+how, func(t *testing.T) {
				d := page(squeezed(func(width string) *ui.Node {
					return text(css.Style(style + "; " + width))
				})...)
				r := uichrome.Match(t, d, geom.V2(800, 4000))
				t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			})
		}
	}
}
