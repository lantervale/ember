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

// A sidebar's float ends where the margin of the page beside it does: a row of negative
// margins in that page reaches past it on both sides.
func TestARowReachesPastItsBlockBesideASidebarAsInChrome(t *testing.T) {
	const sheet = `.room {
	display: flow-root;
	margin-left: 50px;
}

b {
	height: 30px;
}

.row {
	display: flex;
	height: 9px;
	margin: 0 -10px;
}

.cell {
	flex: 1;
}`
	rooms := []ui.Arg{}
	for _, width := range []string{"500px", "733px", "517.3px", "61.7%"} {
		for _, share := range []string{"33.333%", "33.3333333%", "16.66667%", "20%", "calc(100% / 7)"} {
			for _, side := range []string{"left", "right"} {
				float := html.B(css.Style(fmt.Sprintf("float: %s; width: %s", side, share)))
				row := html.Div(ui.Class("row"), html.Div(ui.Class("cell")))
				page := html.Div(css.Style(fmt.Sprintf("margin-%s: %s", side, share)), row)
				room := html.Div(ui.Class("room"), css.Style("width: "+width), float, page)
				rooms = append(rooms, room)
			}
		}
	}
	page := styled(sheet, html.Div(rooms...))

	matchPages(t, geom.V2(1200, 800), map[string]*ui.Document{"widths and shares": page})
}
