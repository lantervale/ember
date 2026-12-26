package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestAZeroAreaBoxAddsNothingToItsParentsScrollableOverflow(t *testing.T) {
	for _, overflow := range []string{"visible", "hidden"} {
		for _, display := range []string{"block", "flex", "flow-root", "grid"} {
			child := html.Div(css.Style("height: 2000px"))
			box := html.Div(css.Style("contain: layout; height: 0; width: 0; display: " + display + "; overflow: " + overflow))
			box.Append(child)
			d := usual.Document(ui.BrowserSheets())
			d.Body().Append(box)
			d.Layout(geom.V2(800, 600))

			boxes, _ := d.BoxesOf(box)

			assert.InDelta(t, 0, boxes.Scrollable.Y, 0.5, display+", overflow: "+overflow)
		}
	}
}

func TestALayoutContainedBoxOverflowsByItsEndPaddingAsAScrollerDoes(t *testing.T) {
	for _, display := range []string{"block", "flex", "flow-root", "grid", "inline-flex", "inline-grid"} {
		var heights []float32
		for _, overflow := range []string{"visible", "hidden"} {
			child := html.Div(css.Style("width: 1px; min-width: 1px; height: 2000px"))
			box := html.Div(css.Style("contain: layout; height: 0; width: 0; padding: 2px; display: " + display +
				"; overflow: " + overflow))
			box.Append(child)
			d := usual.Document(ui.BrowserSheets())
			d.Body().Append(box)
			d.Layout(geom.V2(800, 600))

			boxes, _ := d.BoxesOf(box)
			heights = append(heights, boxes.Scrollable.Y)
		}

		assert.InDelta(t, heights[1], heights[0], 0.5, display)
	}
}
