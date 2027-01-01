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

// TestPaddingInPercentOfVerticalTextAsInChrome has vertical text with a padding in percent, on
// all sides and on one, in containers of a height and of none, as each kind of box, and
// horizontal text so in a vertical container.
func TestPaddingInPercentOfVerticalTextAsInChrome(t *testing.T) {
	containers := []string{
		"height: 300px",
		"",
		"display: flex; align-items: start; height: 300px",
		"display: flex; flex-direction: column",
		"display: grid; height: 300px",
		"display: inline-block; height: 300px",
		"writing-mode: vertical-lr; height: 300px",
	}
	paddings := []string{"10%", "10% 0 0", "0 10% 0 0", "0 0 5%", "0 0 0 calc(5% + 3px)", "2% 4px 6% 8%"}
	items := []string{
		"",
		"float: left",
		"display: inline-block",
		"position: absolute",
		"height: 120px; box-sizing: border-box",
		"width: 90px",
	}
	for _, container := range containers {
		t.Run(container, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; font: 16px/20px Go; }
				section { display: flow-root; width: 400px; height: 500px; }
				section > div { position: relative; ` + container + `; }
			`))
			mode := "vertical-rl"
			if container == containers[len(containers)-1] {
				mode = "horizontal-tb"
			}
			for _, padding := range paddings {
				for _, item := range items {
					style := css.Style("writing-mode: " + mode + "; padding: " + padding + "; " + item)
					text := html.Article(style, html.Span(ui.Text("some words that wrap")))
					d.Body().Append(html.Section(html.Div(text)))
				}
			}

			uichrome.Match(t, d, geom.V2(600, 400))
		})
	}
}
