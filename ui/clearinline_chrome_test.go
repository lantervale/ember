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
// of a line that stands beside a float of the left, of the right, or of both, and before its
// first word.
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
				style := css.Style("float: " + side + "; clear: " + clearing)
				among := html.P(
					html.Span(floatsOf(beside)...),
					ui.Text("ab "),
					html.B(style),
					ui.Text("ab"),
				)
				d.Body().Append(among)
				before := html.P(
					ui.Text("ab"),
					html.Br(),
					html.Span(floatsOf(beside)...),
					html.B(style),
					ui.Text("ab"),
				)
				d.Body().Append(before)
			}
		}
	}

	uichrome.Match(t, d, geom.V2(600, 400))
}

// floatsOf are a float of each of sides.
func floatsOf(sides []string) []ui.Arg {
	floats := []ui.Arg{}
	for _, side := range sides {
		if side == "left" {
			floats = append(floats, html.I())
		} else {
			floats = append(floats, html.U())
		}
	}

	return floats
}
