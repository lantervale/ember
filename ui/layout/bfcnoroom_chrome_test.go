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

// A box no float may overlap stays at the top beside a float that leaves it no room, as
// long as it can be of no width; anything it needs sends it below.
func TestABoxThatCanBeOfNoWidthStaysBesideAWideFloatAsInChrome(t *testing.T) {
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
}

i {
	display: inline-block;
	width: 7px;
	height: 9px;
}`
	boxes := map[string]string{
		"auto":                       "",
		"a width":                    "width: 20px",
		"a width of none":            "width: 0",
		"a width in percent":         "width: 50%",
		"padding":                    "padding: 0 3px",
		"a border":                   "border-left: 2px solid",
		"min-width":                  "min-width: 5px",
		"a left margin":              "margin-left: 10px",
		"a left margin past a float": "margin-left: 130px",
		"a right margin":             "margin-right: 10px",
		"lower than the float":       "height: 30px",
		"a table":                    "display: table",
		"a flex box":                 "display: flex",
		"a grid":                     "display: grid",
		"a table of no width":        "display: table; width: 0",
		"a table of little width":    "display: table; width: 4px",
	}

	for name, style := range boxes {
		t.Run(name, func(t *testing.T) {
			rooms := []ui.Arg{}
			for _, wide := range []int{90, 99, 100, 101, 120} {
				for _, side := range []string{"left", "right"} {
					float := html.B(css.Style(fmt.Sprintf("float: %s; width: %dpx; height: 20px", side, wide)))
					box := html.Div(ui.Class("box"), css.Style(style), html.I())
					block := html.Div(ui.Class("block"), float, box)
					rooms = append(rooms, html.Div(ui.Class("room"), block))
				}
			}
			page := styled(sheet, html.Div(rooms...))

			matchPages(t, geom.V2(800, 800), map[string]*ui.Document{"sides and widths": page})
		})
	}
}
