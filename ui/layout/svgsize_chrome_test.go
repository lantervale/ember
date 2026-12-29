//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAnSvgKeepsTheSizeOfItsAttributesAsInChrome gives svg elements a width, a height or both in
// their attributes, with a viewBox and without one, and a rule that says otherwise of their box. A
// width of auto and one below 0, which are no lengths, still differ and are not here.
func TestAnSvgKeepsTheSizeOfItsAttributesAsInChrome(t *testing.T) {
	attributes := [][2]string{
		{"", ""},
		{"100", ""},
		{"", "40"},
		{"100", "40"},
		{"100px", "40px"},
		{" 100 ", "40.5"},
		{"5em", "2em"},
		{"1in", "10mm"},
		{"60pt", "2pc"},
		{"50%", "40"},
		{"100", "50%"},
		{"0", "0"},
		{"0", "40"},
		{"100", "0"},
		{"1rem", "1.5rem"},
	}
	rules := []string{
		"",
		"width: auto; height: auto",
		"height: auto",
		"width: auto",
		"max-width: 60px; height: auto",
		"max-width: 100%; height: auto",
		"width: 60px; height: auto",
		"height: 20px; width: auto",
		"width: 100%; height: auto",
		"height: 100%",
		"max-height: 30px; width: auto",
		"min-width: 150px; height: auto",
		"width: auto; height: auto; padding: 3px; border: 1px solid",
	}
	boxes := []string{
		"",
		"display: inline-block",
		"display: flex",
		"display: flex; flex-direction: column",
		"display: grid",
	}

	for _, viewBox := range []string{"", "0 0 10 10", "0 0 30 10"} {
		t.Run("viewBox "+viewBox, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				.room { display: flow-root; width: 200px; height: 320px; }
			`))
			for _, box := range boxes {
				for _, sides := range attributes {
					for _, rule := range rules {
						args := []ui.Arg{css.Style(rule)}
						if sides[0] != "" {
							args = append(args, ui.Attr("width", sides[0]))
						}
						if sides[1] != "" {
							args = append(args, ui.Attr("height", sides[1]))
						}
						if viewBox != "" {
							args = append(args, ui.Attr("viewBox", viewBox))
						}
						held := html.Div(css.Style(box), html.Svg("", args...))
						d.Body().Append(html.Div(ui.Class("room"), held))
					}
				}
			}

			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
