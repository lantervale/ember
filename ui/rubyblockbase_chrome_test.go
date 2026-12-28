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

// TestABlockInsideTheBaseOfARubyStaysInItAsInChrome lays out rubies whose base holds a
// block in an rb or a span: the annotation stands over the whole base, and the ruby is one.
func TestABlockInsideTheBaseOfARubyStaysInItAsInChrome(t *testing.T) {
	block := func(args ...ui.Arg) *ui.Node {
		box := html.Div(args...)
		box.AddClass("block")

		return box
	}
	bases := map[string][]ui.Arg{
		"an empty block in an rb":   {html.Rb(block())},
		"a block of text in an rb":  {html.Rb(block(ui.Text("base")))},
		"a block of text in a span": {html.Span(block(ui.Text("base")))},
		"a block deeper":            {html.Rb(html.Span(block(ui.Text("base"))))},
		"text before and after it":  {html.Rb(ui.Text("one"), block(ui.Text("two")), ui.Text("three"))},
		"a block between two texts": {ui.Text("x "), html.Rb(block(ui.Text("base"))), ui.Text(" y")},
		"two blocks":                {html.Rb(block(ui.Text("one")), block(ui.Text("two")))},
	}
	for name, base := range bases {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; padding: 30px 8px; font-size: 20px; }
				rt { font-size: 10px; }
				.block { width: 160px; }
			`))
			ruby := html.Ruby(base...)
			ruby.Append(html.Rt(ui.Text("a b c")))
			d.Body().Append(html.Div(
				ui.Text("before "),
				ruby,
				ui.Text(" after"),
			))
			uichrome.MatchScaled(t, d, geom.V2(500, 300), 1)
		})
	}
}

// TestAnAnnotationStandsOnWhatItsBaseHoldsAsInChrome lays rubies out whose base holds a box
// or text of another size or place: the annotation stands on the em box of the texts and
// the border box of the boxes, and on the line itself over a base with nothing in it.
func TestAnAnnotationStandsOnWhatItsBaseHoldsAsInChrome(t *testing.T) {
	styled := func(style string, args ...ui.Arg) ui.Arg {
		return html.Span(append(args, css.Style(style))...)
	}
	box := func(style string, args ...ui.Arg) ui.Arg {
		return styled("display: inline-block; width: 30px; "+style, args...)
	}
	bases := map[string]func() []ui.Arg{
		"a tall box":          func() []ui.Arg { return []ui.Arg{box("height: 40px")} },
		"a low box":           func() []ui.Arg { return []ui.Arg{box("height: 5px")} },
		"a box with a margin": func() []ui.Arg { return []ui.Arg{box("height: 10px; margin: 10px")} },
		"an empty box":        func() []ui.Arg { return []ui.Arg{box("")} },
		"a box of tall lines": func() []ui.Arg { return []ui.Arg{box("line-height: 60px", ui.Text("a"))} },
		"text and a tall box": func() []ui.Arg { return []ui.Arg{ui.Text("a"), box("height: 40px")} },
		"text and a low box":  func() []ui.Arg { return []ui.Arg{ui.Text("a"), box("height: 5px")} },
		"a box under the baseline": func() []ui.Arg {
			return []ui.Arg{ui.Text("a"), box("height: 40px; vertical-align: -10px")}
		},
		"larger text": func() []ui.Arg {
			return []ui.Arg{ui.Text("a"), styled("font-size: 30px", ui.Text("b"))}
		},
		"smaller text alone": func() []ui.Arg { return []ui.Arg{styled("font-size: 10px", ui.Text("b"))} },
		"raised text": func() []ui.Arg {
			return []ui.Arg{ui.Text("a"), styled("vertical-align: 10px", ui.Text("b"))}
		},
		"raised text alone": func() []ui.Arg { return []ui.Arg{styled("vertical-align: 10px", ui.Text("b"))} },
	}
	for name, base := range bases {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; padding: 60px 8px; font-size: 20px; }
				rt { font-size: 10px; }
				.under { ruby-position: under; }
			`))
			for _, class := range []string{"over", "under"} {
				ruby := html.Ruby(base()...)
				ruby.Append(html.Rt(ui.Text("n")))
				d.Body().Append(html.Div(ui.Class(class), ui.Text("z "), ruby))
			}
			uichrome.MatchScaled(t, d, geom.V2(500, 400), 1)
		})
	}
}

// TestAnAnnotationOverNothingStandsOnTheLineAsInChrome lays rubies out whose base has
// nothing in it, or that have none: the annotation stands on the line the ruby is in, as tall
// as its block makes it, whatever the ruby's own line height.
func TestAnAnnotationOverNothingStandsOnTheLineAsInChrome(t *testing.T) {
	bases := map[string]func() []ui.Arg{
		"no base": func() []ui.Arg { return nil },
		"an empty box": func() []ui.Arg {
			return []ui.Arg{html.Span(css.Style("display: inline-block; width: 30px"))}
		},
		"an empty box in smaller text": func() []ui.Arg {
			return []ui.Arg{html.Rb(css.Style("font-size: 0"), html.Div(css.Style("width: 30px")))}
		},
	}
	for name, base := range bases {
		for _, class := range []string{"plain", "tall", "tall under"} {
			t.Run(name+", "+class, func(t *testing.T) {
				d := usual.Document(css.CSS(`
					body { margin: 0; padding: 60px 8px; font-size: 20px; line-height: 20px; }
					rt { font-size: 10px; }
					.tall { line-height: 60px; }
					.tall ruby { line-height: 0; }
					.under { ruby-position: under; }
				`))
				ruby := html.Ruby(base()...)
				ruby.Append(html.Rt(ui.Text("n")))
				d.Body().Append(html.Div(ui.Class(strings.Fields(class)...), ruby))
				uichrome.MatchScaled(t, d, geom.V2(500, 300), 1)
			})
		}
	}
}
