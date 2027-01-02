//go:build chrome

package layout_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// A float that takes no width stands beside any other, at the top, however little room is
// left: a wide float may fill its block or reach past it.
func TestAFloatOfNoWidthStandsBesideAWideOneAsInChrome(t *testing.T) {
	const sheet = `.room {
	display: flow-root;
	margin-left: 200px;
	width: 200px;
}

p {
	margin: 0;
	width: 100px;
}`
	narrow := map[string]string{
		"no width":               "width: 0; height: 12px",
		"no width and no height": "width: 0; height: 0",
		"a point wide":           "width: 1px; height: 12px",
		"no height":              "width: 5px; height: 0",
		"a margin of its width":  "width: 10px; height: 12px; margin-left: -10px",
		"a margin of more":       "width: 10px; height: 12px; margin-left: -15px",
		"a margin of much more":  "width: 10px; height: 12px; margin-left: -50px",
	}
	float := func(side, style string) *ui.Node {
		return html.B(css.Style("float: " + side + "; " + style))
	}
	sides := []string{"left", "right"}

	for name, style := range narrow {
		t.Run(name, func(t *testing.T) {
			rooms := []ui.Arg{}
			for _, wide := range []int{99, 100, 101, 120} {
				for i := range 4 {
					first := float(sides[i/2], fmt.Sprintf("width: %dpx; height: 20px", wide))
					second := float(sides[i%2], style)
					last := float("left", "width: 10px; height: 12px")
					room := html.Div(
						ui.Class("room"),
						html.P(first, second, last, html.Span(ui.Text("ab"))),
					)
					rooms = append(rooms, room)
				}
			}
			page := styled(sheet, html.Div(rooms...))

			matchPages(t, geom.V2(800, 800), map[string]*ui.Document{"sides and widths": page})
		})
	}
}
