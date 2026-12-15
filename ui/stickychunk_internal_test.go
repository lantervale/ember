package ui

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stickyPage is tallPage with a sticky header over its rows and a fixed
// badge in its corner, settled.
func stickyPage(t *testing.T) (*Document, *platform.Window, *world.World) {
	t.Helper()
	sheet := `body { margin: 0 } p { margin: 0; height: 30px }
		header { position: sticky; top: 0; height: 20px; background: #246 }
		.badge { position: fixed; right: 20px; bottom: 10px; width: 30px; height: 30px; background: #c33 }`
	doc := NewDocument(ScrollingViewport(), CSS(sheet))
	doc.Body().Append(Header(Text("Stuck")))
	for i := range 100 {
		doc.Body().Append(P(Text(fmt.Sprintf("row %d of the page", i))))
	}
	doc.Body().Append(Div(Class("badge")))
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 190))
	w.RunFrames(3)

	return doc, win, w
}

// offsets counts the references of front by their placement's offset.
func offsets(front *draw.List) map[geom.Vec2]int {
	by := map[geom.Vec2]int{}
	for _, r := range front.Refs {
		by[r.Placement.Offset]++
	}
	return by
}

func TestAScrolledPageWithAStickyHeaderPlacesItsChunksAndPaintsNothing(t *testing.T) {
	doc, win, w := stickyPage(t)
	before := repaintsIn(w)
	still := len(draw.FrontFor(w, win).Vertices)

	doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 37))
	w.RunFrames(1)

	assert.Equal(t, before, repaintsIn(w), "a scroll places the page, the header and the badge; nothing repaints")
	assert.True(t, doc.replay.replayedLast)
	front := draw.FrontFor(w, win)
	by := offsets(front)
	assert.Equal(t, 2, by[geom.Vec2{}], "the header stuck and the badge held: placed where they were")
	assert.GreaterOrEqual(t, by[geom.V2(0, -37)], 2, "the page round them moved up by the scroll")
	assert.Len(t, by, 2, "no other placement")
	assert.Equal(t, still, len(front.Vertices), "only the scrollbars are drawn")
}

func TestAStickyHeaderIsPlacedOnWholePixelsAsThePageIs(t *testing.T) {
	doc, win, w := stickyPage(t)

	doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 37.3))
	w.RunFrames(1)

	by := offsets(draw.FrontFor(w, win))
	assert.GreaterOrEqual(t, by[geom.V2(0, -37)], 2, "the page is placed on whole pixels")
	assert.Equal(t, 2, by[geom.Vec2{}],
		"the header stuck at 37.3 points and the badge held land on the pixel the scroll is drawn at")
	assert.Len(t, by, 2)
}

func TestAScrolledBoxInsideThePageRepaintsIt(t *testing.T) {
	doc := NewDocument(ScrollingViewport(), CSS(`body { margin: 0 } p { margin: 0; height: 30px }
		.pane { height: 60px; overflow: auto }`))
	pane := Div(Class("pane"))
	for i := range 10 {
		pane.Append(P(Text(fmt.Sprintf("line %d", i))))
	}
	doc.Body().Append(pane)
	for i := range 100 {
		doc.Body().Append(P(Text(fmt.Sprintf("row %d of the page", i))))
	}
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	before := repaintsIn(w)

	doc.setScroll(doc.scroller(pane), geom.V2(0, 30))
	w.RunFrames(1)

	assert.Equal(t, before+1, repaintsIn(w), "a scroller inside the page is no chunk of its own: the page paints")
	require.False(t, doc.replay.replayedLast)
}
