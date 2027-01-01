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

// TestALineWithoutWordsBesideAWideFloatAsInChrome has a first line of nothing but a br, of an
// empty inline-block and of a word, beside a float narrower than the block, as wide and wider,
// between two that leave room, none, and overlap, and before one, of
// a height and of none, that goes below the first.
func TestALineWithoutWordsBesideAWideFloatAsInChrome(t *testing.T) {
	starts := map[string]func() []ui.Arg{
		"br":    func() []ui.Arg { return []ui.Arg{html.Br()} },
		"empty": func() []ui.Arg { return []ui.Arg{html.Span(css.Style("display: inline-block")), html.Br()} },
		"word":  func() []ui.Arg { return []ui.Arg{html.Span(ui.Text("ab")), html.Br()} },
	}
	for name, start := range starts {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				p { margin: 0 0 40px; width: 100px; font: 16px/20px Go; }
				b { height: 12px; }
			`))
			for _, side := range []string{"left", "right"} {
				for _, wide := range []string{"90px", "100px", "120px"} {
					for _, indent := range []string{"0", "10px"} {
						line := []ui.Arg{
							css.Style("text-indent: " + indent),
							html.B(css.Style("float: " + side + "; width: " + wide)),
						}
						line = append(line, start()...)
						line = append(line, html.Span(ui.Text("go on")))
						d.Body().Append(html.P(line...))
					}
				}
			}
			for _, wide := range []string{"40px", "50px", "60px"} {
				line := []ui.Arg{
					html.B(css.Style("float: left; width: 50px")),
					html.B(css.Style("float: right; width: " + wide + "; margin-top: -4px")),
				}
				line = append(line, start()...)
				line = append(line, html.Span(ui.Text("go on")))
				d.Body().Append(html.P(line...))
			}
			for _, first := range []string{"90px", "100px", "120px"} {
				for _, sides := range [][2]string{{"left", "right"}, {"right", "left"}, {"left", "left"}} {
					for _, height := range []string{"12px", "0"} {
						line := []ui.Arg{
							html.B(css.Style("float: " + sides[0] + "; height: 30px; width: " + first)),
							html.B(css.Style("float: " + sides[1] + "; width: 20px; height: " + height)),
						}
						line = append(line, start()...)
						line = append(line, html.Span(ui.Text("go on")))
						d.Body().Append(html.P(line...))
					}
				}
			}
			uichrome.Match(t, d, geom.V2(600, 400))
		})
	}
}

// TestALineThatDoesNotWrapBesideAWideFloatAsInChrome has words of both directions that do not
// wrap beside a float narrower than the block, as wide and wider.
func TestALineThatDoesNotWrapBesideAWideFloatAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
		body { margin: 0; }
		p { margin: 0 200px 40px; width: 100px; font: 16px/20px Go; white-space: nowrap; }
		b { height: 30px; }
	`))
	for _, direction := range []string{"ltr", "rtl"} {
		for _, side := range []string{"left", "right"} {
			for _, wide := range []string{"90px", "100px", "150px"} {
				d.Body().Append(html.P(
					css.Style("direction: "+direction),
					html.B(css.Style("float: "+side+"; width: "+wide)),
					html.Span(ui.Text("go on")),
				))
			}
		}
	}

	uichrome.Match(t, d, geom.V2(600, 400))
}
