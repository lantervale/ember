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

// zeroAreaCase is a box with a child of no width or no height, and the
// scroll sizes headless Chrome 157 reads of it.
type zeroAreaCase struct {
	box, child       string
	scrollW, scrollH float32
}

func zeroAreaCases() []zeroAreaCase {
	return []zeroAreaCase{
		{"width: 100px; height: 100px; overflow: hidden; padding: 10px 5px",
			"width: 0; height: 200px; margin-bottom: 50px", 110, 270},
		{"width: 100px; height: 100px; overflow: visible; padding: 10px 5px",
			"width: 0; height: 200px; margin-bottom: 50px", 110, 120},
		{"width: 100px; height: 0; overflow: visible", "width: 0; height: 2000px", 100, 0},
		{"width: 100px; height: 0; overflow: hidden", "width: 0; height: 2000px", 100, 2000},
		{"width: 0; height: 0; overflow: hidden", "width: 0; height: 2000px", 0, 0},
		{"width: 0; height: 100px; overflow: hidden", "width: 0; height: 2000px", 0, 100},
		{"width: 0; height: 100px; overflow: hidden", "width: 200px; height: 0", 200, 100},
		{"width: 100px; height: 0; overflow: hidden", "width: 200px; height: 0", 100, 0},
		{"width: 100px; height: 100px; overflow: hidden", "width: 200px; height: 0", 200, 100},
		{"width: 100px; height: 100px; overflow: hidden", "width: 0; height: 200px", 100, 200},
		{"width: 100px; height: 100px; overflow: visible", "width: 200px; height: 0", 100, 100},
		{"width: 100px; height: 100px; overflow: visible", "width: 200px; height: 200px", 200, 200},
		{"contain: layout; width: 0; height: 0; overflow: visible", "height: 2000px", 0, 0},
		{"contain: layout; width: 0; height: 0; overflow: hidden", "height: 2000px", 0, 0},
		{"contain: layout; width: 100px; height: 0; overflow: visible", "height: 2000px", 100, 2000},
	}
}

// scrollSizeOf is the scroll size light reads of n: its scrollable
// overflow, at least its padding box less its scrollbars.
func scrollSizeOf(d *ui.Document, n *ui.Node) geom.Vec2 {
	boxes, _ := d.BoxesOf(n)
	client := geom.V2(boxes.Padding.W, boxes.Padding.H).Sub(boxes.Scrollbar)

	return geom.V2(max(boxes.Scrollable.X, client.X), max(boxes.Scrollable.Y, client.Y))
}

func TestAZeroAreaBoxCountsInScrollableOverflowAsChromeCountsIt(t *testing.T) {
	for _, c := range zeroAreaCases() {
		box := html.Div(css.Style(c.box), html.Div(css.Style(c.child)))
		d := usual.Document(ui.BrowserSheets(), ui.OverlayScrollbars(), css.CSS("body { margin: 0 } div { line-height: 0 }"))
		d.Body().Append(box)
		d.Layout(geom.V2(800, 600))

		assert.Equal(t, geom.V2(c.scrollW, c.scrollH), scrollSizeOf(d, box), c.box+" | "+c.child)
	}
}

func TestAnEmptyRelativeBlockShiftedAsideWidensNoPage(t *testing.T) {
	d := usual.Document(ui.BrowserSheets())
	run := html.Div(ui.Text("Run-in header"), html.Div(css.Style("position: relative; top: 2em; left: 3em")))
	d.Body().Append(run, html.Div(ui.Text("Some text.")))
	d.Layout(geom.V2(800, 600))

	boxes, _ := d.BoxesOf(d.HTML())
	assert.LessOrEqual(t, boxes.Scrollable.X, float32(800), "nothing reaches past the viewport's right edge")
}
