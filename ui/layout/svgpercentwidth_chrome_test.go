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

// TestABoxIsAsWideAsAnSvgOfAShareOfItAsksAsInChrome sets an svg that has proportions alone in boxes
// as wide as their content, alone and above a text.
func TestABoxIsAsWideAsAnSvgOfAShareOfItAsksAsInChrome(t *testing.T) {
	boxes := []string{
		"display: inline-block",
		"display: inline-block; max-width: 80px",
		"float: left",
		"display: table",
		"display: inline-grid",
		"position: absolute",
		"width: max-content",
		"width: fit-content",
	}
	sizes := []string{
		"",
		"width: 100%",
		"width: 50%",
		"max-width: 100%",
		"width: calc(50% + 7px)",
		"width: 100%; height: 20px",
		"width: 100%; max-width: 70px",
		"width: 100%; padding: 3px",
	}
	for _, room := range []string{"20px", "160px", "500px"} {
		d := usual.Document(css.CSS(`
			body { margin: 0; }
			.room { display: flow-root; position: relative; width: ` + room + `; height: 520px; }
		`))
		for _, box := range boxes {
			for _, size := range sizes {
				alone := html.Svg("", ui.Attr("viewBox", "0 0 10 10"), css.Style(size))
				above := html.Svg("", ui.Attr("viewBox", "0 0 10 10"), css.Style(size))
				words := html.Div(ui.Text("some words"))

				d.Body().Append(
					html.Div(ui.Class("room"), html.Div(css.Style(box), alone)),
					html.Div(ui.Class("room"), html.Div(css.Style(box), above, words)),
				)
			}
		}

		r := uichrome.Match(t, d, geom.V2(800, 600))
		t.Logf("in %s: %d boxes, max delta %.3f pt", room, r.Boxes, r.MaxDelta)
	}
}
