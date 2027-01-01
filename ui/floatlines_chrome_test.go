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

// TestABoxAsWideAsItsLinesWithFloatsAsInChrome holds content with floats and forced breaks in
// each kind of box that takes its width from it, with room to spare and with little.
func TestABoxAsWideAsItsLinesWithFloatsAsInChrome(t *testing.T) {
	left := func(style string) *ui.Node { return html.I(css.Style(style)) }
	right := func(style string) *ui.Node { return html.B(css.Style(style)) }
	word := func(text string) *ui.Node { return html.Span(ui.Text(text)) }
	contents := map[string]func() []ui.Arg{
		"first line": func() []ui.Arg {
			return []ui.Arg{left("width: 40px"), word("ab"), html.Br(), word("of some words")}
		},
		"second line": func() []ui.Arg {
			return []ui.Arg{word("of some words"), html.Br(), word("ab"), left("width: 40px"), right("width: 25px")}
		},
		"each line": func() []ui.Arg {
			return []ui.Arg{left("width: 40px"), html.Br(), left("width: 55px"), html.Br(), right("width: 30px")}
		},
		"in a span": func() []ui.Arg {
			return []ui.Arg{word("ab"), html.Br(), html.Em(ui.Text("of "), left("width: 40px"), ui.Text("it"))}
		},
		"cleared": func() []ui.Arg {
			return []ui.Arg{left("width: 70px"), left("width: 40px; clear: left"), word("ab")}
		},
		"cleared on the other side": func() []ui.Arg {
			return []ui.Arg{left("width: 20px"), right("width: 15px"), right("width: 40px; clear: left"), word("ab")}
		},
		"between blocks": func() []ui.Arg {
			return []ui.Arg{right("width: 70px"), html.P(word("ab")), left("width: 40px"), html.P(word("of some"))}
		},
		"before text after a block": func() []ui.Arg {
			return []ui.Arg{left("width: 70px"), word("ab"), html.P(word("ab")), left("width: 40px"), word("of some")}
		},
		"pulled out": func() []ui.Arg {
			return []ui.Arg{left("width: 20px; margin-left: -50px"), word("ab"), html.Br(), word("x")}
		},
	}
	boxes := map[string]string{
		"max-content":     "width: max-content",
		"min-content":     "width: min-content",
		"fit-content":     "width: fit-content",
		"float":           "float: left",
		"inline-block":    "display: inline-block",
		"positioned":      "position: absolute",
		"table":           "display: table",
		"table cell":      "display: table-cell",
		"flex item":       "flex: none",
		"grid item":       "justify-self: start",
		"vertical":        "writing-mode: vertical-rl; height: max-content",
		"with an indent":  "width: max-content; text-indent: 15px",
		"of preserved":    "width: max-content; white-space: pre",
		"with a max-size": "width: max-content; max-width: 90px",
	}
	parents := map[string]string{"flex item": "display: flex", "grid item": "display: grid"}
	for name, box := range boxes {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; font: 16px/20px Go; }
				section { position: relative; height: 120px; overflow: hidden; ` + parents[name] + `; }
				div { ` + box + `; }
				p { margin: 0; }
				i { float: left; height: 12px; }
				b { float: right; height: 12px; }
			`))
			for _, content := range contents {
				for _, room := range []string{"width: 380px", "width: 100px"} {
					d.Body().Append(html.Section(css.Style(room), html.Div(content()...)))
				}
			}
			uichrome.Match(t, d, geom.V2(400, 2200))
		})
	}
}
