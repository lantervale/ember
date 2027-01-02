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

// A float of no height holds back the lines that would cross the place it stands at, and the
// boxes no float may overlap, but not what starts there or ends there.
func TestNothingCrossesAFloatOfNoHeightAsInChrome(t *testing.T) {
	const sheet = `.room {
	display: flow-root;
	margin-left: 200px;
	width: 100px;
	font-size: 0;
	line-height: 0;
}

i {
	display: inline-block;
	width: 20px;
	height: 9px;
}`
	float := func(side string, width, height int) *ui.Node {
		return html.B(css.Style(fmt.Sprintf("float: %s; width: %dpx; height: %dpx", side, width, height)))
	}

	for _, above := range []int{0, 30, 90, 100} {
		t.Run(fmt.Sprintf("below one %d wide", above), func(t *testing.T) {
			rooms := []ui.Arg{}
			for _, wide := range []int{0, 20, 40, 80, 100, 120} {
				for _, side := range []string{"left", "right"} {
					for _, height := range []int{9, 12, 18} {
						room := html.Div(ui.Class("room"), float("left", above, height), float(side, wide, 0))
						for range 9 {
							room.Append(html.I())
						}
						box := html.Div(ui.Class("room"), float("left", above, height), float(side, wide, 0),
							html.Div(css.Style("overflow: hidden; height: 15px")))
						rooms = append(rooms, room, box)
					}
				}
			}
			page := styled(sheet, html.Div(rooms...))

			matchPages(t, geom.V2(800, 800), map[string]*ui.Document{"sides and widths": page})
		})
	}
}
