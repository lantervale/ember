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

// TestWidthOfAWrappingColumnAsInChrome has a flex column that wraps in containers as wide as
// their content and as their room, with heights that break it into lines and without.
func TestWidthOfAWrappingColumnAsInChrome(t *testing.T) {
	containers := []string{
		"display: block",
		"display: inline-block",
		"position: absolute; height: 90px",
		"float: left; height: 90px",
		"width: min-content",
		"width: max-content; height: 90px",
		"display: flex",
		"display: inline-flex; height: 90px",
		"display: flex; flex-direction: column; align-items: start",
		"display: grid; grid-template-columns: auto auto",
		"display: grid; grid-template-columns: auto auto; height: 90px",
	}
	heights := []string{
		"height: auto",
		"height: 60px",
		"max-height: 60px",
		"height: 80%",
		"max-height: 80%",
	}
	widths := []string{"width: auto", "width: min-content", "width: max-content", "width: fit-content"}
	for _, container := range containers {
		t.Run(container, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; font: 16px/20px Go; }
				section { position: relative; height: 130px; }
				section > div { ` + container + `; }
				article { display: flex; flex-flow: column wrap; align-content: start; gap: 0 5px; }
			`))
			for _, room := range []string{"400px", "70px"} {
				for _, height := range heights {
					for _, width := range widths {
						column := html.Article(
							css.Style(height+"; "+width),
							html.Div(css.Style("height: 30px"), ui.Text("ab cd")),
							html.Div(css.Style("height: 20px; width: 40px")),
							html.Div(css.Style("height: 25px"), ui.Text("abc")),
							html.Div(css.Style("height: 30px; width: 20px")),
						)
						d.Body().Append(html.Section(css.Style("width: "+room), html.Div(column)))
					}
				}
			}

			uichrome.Match(t, d, geom.V2(600, 400))
		})
	}
}
