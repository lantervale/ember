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

// Beside a float, a box no float may overlap has the room up to its block's edges alone: a
// margin of less than none takes it past them only where no float stands.
func TestNegativeMarginsGiveABoxNoRoomBesideAFloatAsInChrome(t *testing.T) {
	const sheet = `.room {
	display: flow-root;
	margin-left: 200px;
	width: 200px;
}

.block {
	width: 100px;
}

.box {
	overflow: hidden;
	height: 9px;
}`
	boxes := map[string]string{
		"both sides":               "margin: 0 -10px",
		"to the left":              "margin-left: -10px",
		"to the right":             "margin-right: -10px",
		"both sides, and a width":  "margin: 0 -10px; width: 20px",
		"to the left, and a width": "margin-left: -10px; width: 20px",
		"one of each":              "margin: 0 -10px 0 5px",
	}

	for name, style := range boxes {
		t.Run(name, func(t *testing.T) {
			rooms := []ui.Arg{}
			for _, wide := range []int{0, 10, 50, 80, 89, 90, 95, 100, 120} {
				for _, side := range []string{"left", "right"} {
					float := html.B(css.Style(fmt.Sprintf("float: %s; width: %dpx; height: 20px", side, wide)))
					box := html.Div(ui.Class("box"), css.Style(style))
					block := html.Div(ui.Class("block"), float, box)
					rooms = append(rooms, html.Div(ui.Class("room"), block))
				}
			}
			page := styled(sheet, html.Div(rooms...))

			matchPages(t, geom.V2(800, 800), map[string]*ui.Document{"sides and widths": page})
		})
	}
}
