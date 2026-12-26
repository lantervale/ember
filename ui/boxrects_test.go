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

// between is the smallest rectangle holding all of rects.
func between(rects []geom.Rect) geom.Rect {
	all := rects[0]
	for _, r := range rects[1:] {
		right := max(all.X+all.W, r.X+r.W)
		bottom := max(all.Y+all.H, r.Y+r.H)
		all.X, all.Y = min(all.X, r.X), min(all.Y, r.Y)
		all.W, all.H = right-all.X, bottom-all.Y
	}

	return all
}

func TestAnInlineOnTwoLinesHasARectangleOnEach(t *testing.T) {
	inline := html.Span(css.Style("border: 2px solid; padding: 0 5px"), ui.Text("one"), html.Br(), ui.Text("two words"))
	d := usual.Document()
	d.Body().Append(html.P(ui.Text("Before "), inline, ui.Text(" after")))

	d.Layout(geom.V2(400, 300))
	rects := d.BoxRects(inline)

	assert.Len(t, rects, 2)
	assert.Greater(t, rects[0].X, rects[1].X, "the first follows the text before it")
	assert.Greater(t, rects[1].Y, rects[0].Y)
	assert.Equal(t, inline.Box(), between(rects))
}

func TestABlockCutByColumnsHasARectangleInEach(t *testing.T) {
	cut := html.Div(css.Style("height: 150px"))
	columns := html.Div(css.Style("columns: 2; column-gap: 20px; column-fill: auto; width: 220px; height: 100px"), cut)
	d := usual.Document(css.CSS("body { margin: 0 }"))
	d.Body().Append(columns)

	d.Layout(geom.V2(400, 300))

	assert.Equal(t, []geom.Rect{
		{X: 0, Y: 0, W: 100, H: 100},
		{X: 120, Y: 0, W: 100, H: 50},
	}, d.BoxRects(cut))
}

func TestABoxInOnePieceHasItsBox(t *testing.T) {
	block := html.Div(css.Style("width: 80px; height: 30px; margin: 12px; border: 3px solid"))
	inline := html.Span(ui.Text("one line"))
	d := usual.Document()
	d.Body().Append(block, html.P(inline))

	d.Layout(geom.V2(400, 300))

	assert.Equal(t, []geom.Rect{block.Box()}, d.BoxRects(block))
	assert.Equal(t, []geom.Rect{inline.Box()}, d.BoxRects(inline))
}

func TestTheRectanglesFollowAScroll(t *testing.T) {
	inline := html.Span(ui.Text("one"), html.Br(), ui.Text("two"))
	scroller := html.Div(css.Style("height: 40px; overflow: auto"), html.P(inline), html.Div(css.Style("height: 400px")))
	d := usual.Document(ui.InstantScrolls())
	d.Body().Append(scroller)
	d.Layout(geom.V2(400, 300))
	before := d.BoxRects(inline)

	d.ScrollBy(scroller, geom.V2(0, 25))
	d.Layout(geom.V2(400, 300))

	assert.InDelta(t, before[1].Y-25, d.BoxRects(inline)[1].Y, 0.01)
}

func TestAnElementNotLaidOutHasNoRectangle(t *testing.T) {
	hidden := html.Div(ui.Text("hidden"))
	inside := html.Span(ui.Text("inside"))
	boxless := html.Div(css.Style("display: contents"), ui.Text("boxless"))
	d := usual.Document()
	d.Body().Append(hidden, html.Div(css.Style("display: none"), inside), boxless)

	assert.Empty(t, d.BoxRects(hidden), "before any layout")

	hidden.SetAttr("hidden", "")
	d.Layout(geom.V2(400, 300))

	assert.Empty(t, d.BoxRects(hidden))
	assert.Empty(t, d.BoxRects(inside))
	assert.Empty(t, d.BoxRects(boxless))
	assert.Empty(t, d.BoxRects(html.Div()), "of no Document")
	assert.Empty(t, d.BoxRects(nil))
}
