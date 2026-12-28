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
	assert.Equal(t, d.BorderBox(inline), between(rects))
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

	assert.Equal(t, []geom.Rect{d.BorderBox(block)}, d.BoxRects(block))
	assert.Equal(t, []geom.Rect{d.BorderBox(inline)}, d.BoxRects(inline))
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

func TestABoxCutByColumnsEndsWhereItsOwnHeightDoes(t *testing.T) {
	const wide = 100
	kinds := map[string]string{
		"a row flex box":    "display: flex; flex-flow: row wrap; align-content: start",
		"a column flex box": "display: flex; flex-flow: column nowrap",
		"a grid":            "display: grid; align-content: start",
		"a block":           "display: block",
	}
	tests := map[string][]float32{
		"":                                     {100, 100, 20},
		"max-height: 1000px":                   {100, 100, 20},
		"max-height: 100px":                    {100},
		"max-height: 150px":                    {100, 50},
		"max-height: 200px":                    {100, 100},
		"min-height: 250px; max-height: 100px": {100, 100, 50},
		"height: 150px":                        {100, 50},
		"height: 50px":                         {50},
		"height: 150px; border: solid 5px":     {100, 50},
		"max-height: 150px; padding: 10px 0":   {100, 50},
	}

	for kind, display := range kinds {
		for sizes, want := range tests {
			t.Run(kind+", "+sizes, func(t *testing.T) {
				item := func(after string) *ui.Node {
					return html.Div(css.Style("flex: none; height: 20px; width: 100%; break-after: " + after))
				}
				cut := html.Div(
					css.Style("box-sizing: border-box; "+display+"; "+sizes),
					item("column"),
					item("column"),
					item("auto"),
				)
				columns := html.Div(css.Style("columns: 1; column-gap: 0; column-fill: auto; width: 100px; height: 100px"), cut)
				d := usual.Document(css.CSS("body { margin: 0 }"))
				d.Body().Append(columns)

				d.Layout(geom.V2(800, 600))

				var parts []geom.Rect
				for i, height := range want {
					part := geom.Rect{X: float32(i) * wide, W: wide, H: height}
					parts = append(parts, part)
				}
				assert.Equal(t, parts, d.BoxRects(cut))
			})
		}
	}
}

// What follows a box starts after the box, beside what is left of its content: where Chrome
// 158 puts it.
func TestWhatFollowsABoxStartsAfterItWhereverItsContentGoes(t *testing.T) {
	tests := map[string]struct {
		cut, content, after string
		want                geom.Rect
	}{
		"content broken in the box": {
			cut:     "height: 50px",
			content: "break-before: column; height: 80px",
			after:   "height: 30px",
			want:    geom.Rect{Y: 50, W: 100, H: 30},
		},
		"content past the box": {
			cut:     "height: 50px",
			content: "height: 130px",
			after:   "height: 40px",
			want:    geom.Rect{Y: 50, W: 100, H: 40},
		},
		"a positioned box": {
			cut:     "height: 50px; display: flex; flex-direction: column",
			content: "break-before: column; height: 10px",
			after:   "position: absolute; height: 50px; width: 50px",
			want:    geom.Rect{Y: 50, W: 50, H: 50},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			after := html.Div(css.Style(tt.after))
			flow := html.Div(
				css.Style("position: relative"),
				html.Div(
					css.Style(tt.cut),
					html.Div(css.Style("height: 20px")),
					html.Div(css.Style(tt.content)),
				),
				after,
			)
			columns := html.Div(css.Style("columns: 3; column-gap: 0; column-fill: auto; width: 300px; height: 100px"), flow)
			d := usual.Document(css.CSS("body { margin: 0 }"))
			d.Body().Append(columns)

			d.Layout(geom.V2(800, 600))

			assert.Equal(t, []geom.Rect{tt.want}, d.BoxRects(after))
		})
	}
}

func TestAnItemOfAColumnFlexBoxStartsInTheColumnItsPlaceIsIn(t *testing.T) {
	item := func(height string) *ui.Node { return html.Div(css.Style("height: " + height)) }
	second := item("250px")
	flex := html.Div(
		css.Style("display: flex; flex-flow: column wrap; height: 500px; width: 20px"),
		item("250px"),
		second,
		item("500px"),
	)
	columns := html.Div(css.Style("columns: 5; column-gap: 0; column-fill: auto; width: 100px; height: 100px"), flex)
	d := usual.Document(css.CSS("body { margin: 0 }"))
	d.Body().Append(columns)

	d.Layout(geom.V2(800, 600))

	want := []geom.Rect{
		{X: 40, Y: 50, W: 10, H: 50},
		{X: 60, W: 10, H: 100},
		{X: 80, W: 10, H: 100},
	}
	assert.Equal(t, want, d.BoxRects(second))
}

func TestAnElementEndsOnTheLineOfTheBoxItCloses(t *testing.T) {
	wide := func() *ui.Node {
		return html.Span(css.Style("display: inline-block; width: 100px; height: 20px"))
	}
	tests := map[string]struct {
		inline *ui.Node
		width  float32
	}{
		"a ruby": {
			html.Ruby(css.Style("overflow-wrap: normal"), wide(), html.Rt(ui.Text("x"))),
			100,
		},
		"an inline box": {
			html.Span(wide()),
			100,
		},
		"one with padding": {
			html.Span(css.Style("padding: 0 10px"), wide()),
			120,
		},
		"two, one in the other": {
			html.Span(html.Em(css.Style("padding-right: 5px"), wide())),
			105,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			line := html.Div(css.Style("width: 60px; overflow-wrap: break-word"), tt.inline)
			d := usual.Document()
			d.Body().Append(line)

			d.Layout(geom.V2(400, 300))

			rects := d.BoxRects(tt.inline)
			assert.Len(t, rects, 1)
			assert.Equal(t, tt.width, rects[0].W)
			assert.Less(t, d.BorderBox(line).H, float32(45), "no line is added for the end alone")
		})
	}
}
