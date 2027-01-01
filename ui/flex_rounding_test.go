package ui_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// asScriptReads is v as a page's script reads it: light hands each float32
// over as its shortest decimal.
func asScriptReads(v float32) float64 {
	written := strconv.FormatFloat(float64(v), 'g', -1, 32)
	read, _ := strconv.ParseFloat(written, 64)

	return read
}

// flexEnd is where the box b ends along the axis, its start and size
// added as a script adds them, in a JavaScript number.
func flexEnd(b geom.Rect, row bool) float64 {
	if row {
		return asScriptReads(b.X) + asScriptReads(b.W)
	}
	return asScriptReads(b.Y) + asScriptReads(b.H)
}

// The last item of a flex container whose free space is shared out
// ends where the container ends at every tenth of a pixel, as Chrome's
// layout units keep them: float32 sums of the shares drifted a hair
// past it. From WPT's align-content-rounding, justify-content-rounding
// main-axis-margin-rounding and align-content-stretch-rounding.
func TestTheLastFlexItemEndsWhereItsContainerEnds(t *testing.T) {
	cases := map[string]struct {
		sheet string
		side  string
		row   bool
	}{
		"align-content: space-between": {
			sheet: `#flex {
	display: flex;
	flex-wrap: wrap;
	width: 10px;
	align-content: space-between;
}

#flex > div {
	width: 10px;
	height: 5px;
}`,
			side: "height",
		},
		"align-content: stretch": {
			sheet: `#flex {
	display: flex;
	flex-wrap: wrap;
	width: 10px;
	align-content: stretch;
}

#flex > div {
	width: 10px;
	min-height: 5px;
}`,
			side: "height",
		},
		"justify-content: space-between": {
			sheet: `#flex {
	display: flex;
	justify-content: space-between;
}

#flex > div {
	width: 5px;
	height: 10px;
}`,
			side: "width",
			row:  true,
		},
		"margin-left: auto": {
			sheet: `#flex {
	display: flex;
	height: 10px;
}

#flex > div {
	width: 5px;
	height: 10px;
	margin-left: auto;
}`,
			side: "width",
			row:  true,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			for tenth := range 10 {
				length := fmt.Sprintf("%gpx", 40+float64(tenth)/10)
				doc := usual.Document(ui.BrowserSheets(), css.CSS(c.sheet))
				flex := html.Div(ui.ID("flex"), css.Style(c.side+": "+length))
				var last *ui.Node
				for range 8 {
					last = html.Div()
					flex.Append(last)
				}
				doc.Body().Append(flex)

				doc.Layout(geom.V2(800, 600))

				want := flexEnd(doc.BorderBox(flex), c.row)
				got := flexEnd(doc.BorderBox(last), c.row)
				if got != want {
					t.Errorf("at %s the last item ends at %v, its container at %v", length, got, want)
				}
			}
		})
	}
}
