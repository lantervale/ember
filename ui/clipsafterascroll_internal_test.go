package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAClipAfterAScrollStandsAsAWholePaintHasIt scrolls the smallest pages whose clips stood
// beside their place in a frame placed by a scroll, each frame held to a whole paint.
func TestAClipAfterAScrollStandsAsAWholePaintHasIt(t *testing.T) {
	box := func(style string, held ...Arg) *Node {
		return Div(append([]Arg{Attr("style", style)}, held...)...)
	}

	for name, c := range map[string]struct {
		page   []*Node
		scroll float32
		zoom   float32
	}{
		"a sticky box at the end of the box that cuts it": {
			page: []*Node{
				box("overflow: clip; height: 200px",
					box("height: 30px"),
					box("position: sticky; bottom: 40px; height: 200px; background: teal"),
				),
			},
			scroll: 102,
		},
		"a sticky box in a column that cuts it nowhere": {
			page: []*Node{
				box("contain: paint; height: 600px",
					box("position: sticky; top: 0; height: 50px; background: teal"),
				),
			},
			scroll: 40,
		},
		"a sticky box whose shadow leaves the edge that cut it": {
			page: []*Node{
				box("height: 60px"),
				box("contain: paint; height: 600px",
					box("position: sticky; top: 40px; height: 50px; background: teal; box-shadow: 0 0 0 20px red"),
				),
			},
			scroll: 60,
		},
		"a sticky box whose shadow comes to the edge that cuts it": {
			page: []*Node{
				box("contain: paint; height: 300px",
					box("height: 60px"),
					box("position: sticky; top: 0; height: 50px; background: teal; box-shadow: 0 0 0 20px red"),
				),
			},
			scroll: 240,
		},
		"a sticky box that holds one moved out of the edge that cut it": {
			page: []*Node{
				box("height: 60px"),
				box("contain: paint; height: 600px",
					box("height: 10px"),
					box("position: sticky; top: 40px; height: 50px",
						box("transform: translateY(-20px); height: 30px; background: teal"),
					),
				),
			},
			scroll: 60,
		},
		"a page with a turned box": {
			page: []*Node{
				box("transform: rotate(4deg); height: 400px"),
				box("height: 200px; background: teal"),
			},
			scroll: 249,
		},
		"a sticky box in a smaller one": {
			page: []*Node{
				box("transform: scale(0.9)",
					box("position: sticky; top: 90px", Text("a word")),
					box("height: 200px"),
				),
			},
			scroll: 46,
		},
		"a text field with round corners in a larger box": {
			page: []*Node{
				box("transform: scale(1.25)", Input(Type("text"), Attr("style", "border-radius: 14px"))),
			},
			scroll: 1,
		},
		"dashes round the corners of a box in a smaller one": {
			page: []*Node{
				box("transform: scale(0.7)", box("height: 20px; border: 3px dashed red; border-radius: 9px")),
			},
			scroll: 13,
		},
		"dashes round the corners of a box on a zoomed page": {
			page: []*Node{
				box("height: 20px; border: 3px dashed red; border-radius: 9px"),
			},
			scroll: 7,
			zoom:   1.1,
		},
		"an inset round border in a smaller box on a zoomed page": {
			page: []*Node{
				box("transform: scale(0.7)", box("height: 20px; border: 5px inset gray; border-radius: 12px")),
			},
			scroll: 13,
			zoom:   1.25,
		},
		"a word in a box made flatter": {
			page: []*Node{
				box("transform: scale(1.25, 0.6)", box("height: 20px", Text("word"))),
			},
			scroll: 1,
		},
		"a round border in a turned box": {
			page: []*Node{
				box("transform: rotate(9deg)", box("height: 20px; border: 4px ridge red; border-radius: 40%")),
			},
			scroll: 1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) {
				t.Error("a kept frame is not a whole one: " + what)
			}))

			doc := usualDocument(ScrollingViewport(), sheetText(`body { margin: 0; }`))
			doc.Body().Append(c.page...)
			doc.Body().Append(box("height: 900px"))
			if c.zoom != 0 {
				doc.SetZoom(c.zoom)
			}

			win := platform.NewWindow(platform.Size(300, 260))
			win.Add(doc)
			w := ember.New().AddEntities(win)
			w.RunFrames(3)

			ScrollTo(doc, doc.HTML(), geom.V2(0, c.scroll))
			w.RunFrames(2)
		})
	}
}

// TestAStickyBoxIsPlacedByHalfAPointOnAScreenOfTwoPixelsAPoint scrolls a page by a whole number
// of pixels that is no whole number of points: its header, not stuck yet, is moved with it as it
// was drawn, and nothing is drawn again.
func TestAStickyBoxIsPlacedByHalfAPointOnAScreenOfTwoPixelsAPoint(t *testing.T) {
	doc := usualDocument(ScrollingViewport(), sheetText(`
		body { margin: 0; }
		.before { height: 90px; }
		header { position: sticky; top: 0; height: 20px; background: teal; }
		.after { height: 900px; }
	`))
	doc.Body().Append(
		Div(Class("before")),
		Header(Text("not stuck yet")),
		Div(Class("after")),
	)

	win := platform.NewWindow(platform.Size(300, 260))
	win.Sync(geom.V2(300, 260), geom.V2(600, 520), true)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	before := repaintsIn(w)

	ScrollTo(doc, doc.HTML(), geom.V2(0, 36.5))
	w.RunFrames(1)

	const page, header = 3, 1
	placed := offsets(draw.FrontFor(w, win))
	assert.Equal(t, map[geom.Vec2]int{geom.V2(0, -36.5): page + header}, placed)
	assert.Equal(t, before, repaintsIn(w))
}
