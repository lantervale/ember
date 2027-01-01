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

// TestVerticalTextBreaksAtTheMaxHeightOfItsParentAsInChrome has vertical text longer
// than the window is high in two boxes, each with a height, a bound or nothing that says how
// high it is.
func TestVerticalTextBreaksAtTheMaxHeightOfItsParentAsInChrome(t *testing.T) {
	heights := []string{
		"",
		"height: 100px",
		"height: 300px",
		"max-height: 100px",
		"max-height: 300px",
		"min-height: 100px",
		"min-height: 300px",
		"max-height: 100px; padding: 12px 0; box-sizing: border-box",
		"height: 300px; padding: 12px 0; box-sizing: border-box",
		"max-height: 100px; overflow: auto; scrollbar-width: none",
	}
	for _, kind := range []string{"display: block", "float: left"} {
		t.Run(kind, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				section { display: flow-root; height: 700px; }
				p { ` + kind + `; margin: 0; writing-mode: vertical-rl; font: 16px/20px Go; }
			`))
			for _, outer := range heights {
				for _, inner := range heights {
					text := html.P(html.Span(ui.Text("words that go on for so long that nothing holds them")))
					boxes := html.Div(css.Style(outer), html.Div(css.Style(inner), text))
					d.Body().Append(html.Section(boxes))
				}
			}

			uichrome.Match(t, d, geom.V2(600, 200))
		})
	}
}
