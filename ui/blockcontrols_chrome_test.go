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

// TestABlockControlIsAsWideAsItsContentAsInChrome lays form controls out as blocks without a
// width, and with what else decides one.
func TestABlockControlIsAsWideAsItsContentAsInChrome(t *testing.T) {
	styles := map[string]string{
		"plain":           "",
		"centred":         "margin: 0 auto",
		"a flex box":      "display: flex",
		"a grid":          "display: grid",
		"a width":         "width: 50%",
		"stretched":       "width: stretch",
		"a least width":   "min-width: 300px",
		"a greatest":      "max-width: 20px",
		"right to left":   "direction: rtl",
		"beside a float":  "",
		"over both sides": "position: absolute; left: 0; right: 0",
	}
	for name, style := range styles {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; font: 14px Go; }
				input, select, button, textarea { display: block; font: 14px Go; }
				select { height: 24px; }
				div { position: relative; height: 60px; }
				i { float: left; width: 40px; height: 20px; }
			`))
			controls := []*ui.Node{
				html.Textarea(css.Style(style)),
				html.Select(css.Style(style), html.Option(ui.Text("a"))),
				html.Button(css.Style(style), ui.Text("a button")),
				html.Input(css.Style(style), ui.Type("submit"), ui.Attr("value", "go")),
			}
			if name != "a grid" { // a range has no size as one (docs/05-ui/10-missing.md)
				controls = append(controls, html.Input(css.Style(style), ui.Type("range")))
			}
			for _, control := range controls {
				block := html.Div(control)
				if name == "beside a float" {
					block = html.Div(html.I(), control)
				}
				d.Body().Append(block)
			}
			uichrome.MatchScaled(t, d, geom.V2(500, 400), 1)
		})
	}
}
