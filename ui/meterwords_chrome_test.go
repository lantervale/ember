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

// TestAMeterAndAProgressShowNothingTheyHoldAsInChrome has both controls among words in fonts
// shorter and taller than the bar, empty and holding a word, lines and a block, with Chrome's
// look and without, as a line's box and as a block.
func TestAMeterAndAProgressShowNothingTheyHoldAsInChrome(t *testing.T) {
	controls := map[string]func(...ui.Arg) *ui.Node{"meter": html.Meter, "progress": html.Progress}
	held := []func() []ui.Arg{
		func() []ui.Arg { return nil },
		func() []ui.Arg { return []ui.Arg{ui.Text("words gjy")} },
		func() []ui.Arg { return []ui.Arg{ui.Text("one"), html.Br(), ui.Text("two"), html.Br(), ui.Text("three")} },
		func() []ui.Arg { return []ui.Arg{html.Div(css.Style("height: 70px; width: 300px"), ui.Text("block"))} },
	}
	looks := []string{"", "appearance: none", "display: block", "width: 60px; height: 30px", "float: right", "padding: 4px"}
	for name, control := range controls {
		for _, font := range []string{"8px/10px Go", "16px/20px Go", "40px/50px Go"} {
			t.Run(name+" "+font, func(t *testing.T) {
				d := usual.Document(css.CSS(`
					body { margin: 0; font: ` + font + `; }
					section { margin: 0 0 10px; }
				`))
				for _, look := range looks {
					for _, inside := range held {
						args := append([]ui.Arg{ui.Value("0.5"), css.Style("font: inherit; " + look)}, inside()...)
						d.Body().Append(html.Section(ui.Text("a "), control(args...), html.Span(ui.Text(" b"))))
					}
				}

				uichrome.Match(t, d, geom.V2(600, 400))
			})
		}
	}
}
