//go:build chrome

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// blockControls are HTML's form controls, each given style. The two a text is typed in are there on
// macOS alone: elsewhere Chrome gives them another natural width, inline as in a block
// (docs/05-ui/10-missing.md).
func blockControls(style string) []*ui.Node {
	controls := []*ui.Node{
		html.Select(css.Style(style), html.Option(ui.Text("a"))),
		html.Button(css.Style(style), ui.Text("a button")),
		html.Input(css.Style(style), ui.Type("submit"), ui.Attr("value", "go")),
	}
	if runtime.GOOS != "darwin" {
		return controls
	}

	return append(controls, html.Textarea(css.Style(style)), html.Input(css.Style(style)))
}

// TestABlockControlIsAsWideAsItsContentAsInChrome lays form controls out as blocks, each in a box
// of its own of the style round, with the style own and what else decides a width.
func TestABlockControlIsAsWideAsItsContentAsInChrome(t *testing.T) {
	const padded = "; padding: 3px 10px; border: 2px solid"
	for _, c := range []struct{ name, round, own string }{
		{name: "in a block"},
		{name: "centred", own: "margin: 0 auto"},
		{name: "with margins", own: "margin: 0 20px"},
		{name: "a flex box", own: "display: flex"},
		{name: "a grid", own: "display: grid"},
		{name: "a flow root", own: "display: flow-root"},
		{name: "a percentage", own: "width: 50%"},
		{name: "a percentage, border-box", own: "width: 50%; box-sizing: border-box" + padded},
		{name: "a percentage, content-box", own: "width: 50%; box-sizing: content-box" + padded},
		{name: "padded, border-box", own: "box-sizing: border-box" + padded},
		{name: "padded, content-box", own: "box-sizing: content-box" + padded},
		{name: "stretched", own: "width: stretch"},
		{name: "as its least content", own: "width: min-content"},
		{name: "a least width", own: "min-width: 300px"},
		{name: "a least percentage", own: "min-width: 60%"},
		{name: "a greatest width", own: "max-width: 20px"},
		{name: "a greatest percentage", own: "max-width: 4%"},
		{name: "right to left", own: "direction: rtl"},
		{name: "in a block from right to left", round: "direction: rtl"},
		{name: "in a narrow block", round: "width: 15px"},
		{name: "beside a float", round: "beside a float"},
		{name: "floated", own: "float: left"},
		{name: "floated, a percentage", own: "float: right; width: 30%"},
		{name: "in a flex row", round: "display: flex"},
		{name: "in a flex column", round: "display: flex; flex-direction: column"},
		{name: "in a flex column, at its start", round: "display: flex; flex-direction: column; align-items: flex-start"},
		{name: "in a flex column, a percentage", round: "display: flex; flex-direction: column", own: "width: 40%"},
		{name: "in a grid", round: "display: grid"},
		{name: "in a grid, at its start", round: "display: grid; justify-items: start"},
		{name: "in a grid, a percentage", round: "display: grid; grid-template-columns: 200px 1fr", own: "width: 50%"},
		{name: "over both sides", own: "position: absolute; left: 0; right: 0"},
		{name: "positioned, a percentage", own: "position: absolute; left: 10px; width: 25%"},
		{name: "justified", own: "justify-self: end"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := usual.Document(ui.OverlayScrollbars(), css.CSS(`
				body { margin: 0; font: 14px Go; }
				input, select, button, textarea { display: block; font: 14px Go; }
				select { height: 24px; }
				div { position: relative; height: 60px; }
				i { float: left; width: 40px; height: 20px; }
			`))
			for _, control := range blockControls(c.own) {
				block := html.Div(control)
				if c.round == "beside a float" {
					block = html.Div(html.I(), control)
				} else {
					css.Style(c.round).Apply(block)
				}
				d.Body().Append(block)
			}
			uichrome.MatchScaled(t, d, geom.V2(500, 400), 1)
		})
	}
}
