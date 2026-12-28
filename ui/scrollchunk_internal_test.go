package ui

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tallPage is a Document whose viewport scrolls over a hundred rows of
// text, in a 300 by 200 window, settled.
func tallPage(t *testing.T) (*Document, *platform.Window, *world.World) {
	t.Helper()

	return tallPageStyled(t, ``)
}

// tallPageStyled is tallPage with more of a sheet.
func tallPageStyled(t *testing.T, sheet string) (*Document, *platform.Window, *world.World) {
	t.Helper()
	doc := usualDocument(ScrollingViewport(), sheetText(`body { margin: 0 } p { margin: 0; height: 30px } `+sheet))
	for i := range 100 {
		doc.Body().Append(P(Text(fmt.Sprintf("row %d of the page", i))))
	}
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 190))
	w.RunFrames(3)

	return doc, win, w
}

func TestAScrolledPageReplaysItsChunkPlaced(t *testing.T) {
	doc, win, w := tallPage(t)
	before := repaintsIn(w)

	doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 37))
	w.RunFrames(1)

	assert.Equal(t, before, repaintsIn(w), "a scroll places the chunk, nothing repaints")
	assert.True(t, doc.replay.replayedLast)
	front := draw.FrontFor(w, win)
	require.Len(t, front.Refs, 10, "the page round its four slabs, the boxes and the lines of two bands, and its scrollbars' gap")
	assert.Equal(t, geom.V2(0, -37), front.Refs[0].Placement.Offset, "the page moved up by the scroll")
	assert.Equal(t, geom.V2(0, -37), front.Refs[1].Placement.Offset)
	assert.True(t, front.Refs[0].Placement.Clipped)
	assert.Equal(t, geom.Rect{W: 300, H: 200}, front.Refs[0].Placement.Clip, "cut to the viewport")

	doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 1500))
	w.RunFrames(1)
	assert.Equal(t, before+1, repaintsIn(w), "past the screen built ahead, the page is painted again")
	w.RunFrames(2)
	assert.Equal(t, before+1, repaintsIn(w), "then replays")
	assert.Equal(t, geom.Vec2{}, draw.FrontFor(w, win).Refs[0].Placement.Offset, "built at the new scroll")
	assert.Equal(t, geom.V2(0, 1500), doc.replay.chunk.at)
}

func TestAScrollPlacesTheChunkOnWholeDevicePixels(t *testing.T) {
	doc, win, w := tallPage(t)

	doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 37.3))
	w.RunFrames(1)

	assert.Equal(t, geom.V2(0, -37), draw.FrontFor(w, win).Refs[0].Placement.Offset, "37.3 points are 37 pixels")
}

func TestAStillScrollingPageDrawsItsChunkCutToTheViewport(t *testing.T) {
	_, win, w := tallPage(t)
	front := draw.FrontFor(w, win)

	require.Len(t, front.Refs, 10, "the page round its four slabs, the boxes and the lines of two bands, and its scrollbars' gap")
	assert.Equal(t, geom.Rect{W: 300, H: 200}, front.Refs[0].Placement.Clip)
	assert.Equal(t, geom.Rect{W: 300, H: 200}, front.Refs[1].Placement.Clip)
	extent, ok := front.Extent()
	require.True(t, ok)
	assert.Greater(t, extent.Y+extent.H, float32(300), "the chunk holds a screen below the viewport")
}

func TestAPageWithABackgroundFixedToTheViewportBuildsNoChunk(t *testing.T) {
	doc, win, w := tallPageStyled(t, `html { background: linear-gradient(#000, #fff) fixed }`)
	before := repaintsIn(w)

	assert.False(t, doc.replay.chunk.built, "placed by a scroll, the chunk would move the background")
	assert.Empty(t, draw.FrontFor(w, win).Refs[0].Placement.Clip, "nothing cut: the frame is the viewport")

	doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 37))
	w.RunFrames(1)
	assert.Equal(t, before+1, repaintsIn(w), "a scroll paints the page again")
	w.RunFrames(2)
	assert.Equal(t, before+1, repaintsIn(w), "then it replays")
}

// openSelect clicks the select of doc open, scrolled into view first.
func openSelect(t *testing.T, doc *Document, win *platform.Window, w *world.World, choice *Node) {
	t.Helper()
	doc.ScrollIntoView(choice)
	w.RunFrames(2)
	area, ok := doc.BoxOf(choice)
	require.True(t, ok)
	in := win.Input()
	in.SetMouse(area.Center())
	w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, true)
	w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, false)
	w.RunFrames(2)
	require.True(t, doc.listOpen(), "the select shows its list")
}

func TestAScrollOfAPageWithAnOpenListPaintsWhole(t *testing.T) {
	checked(t)
	doc, win, w := tallPage(t)
	choice := Select(optionElement(Text("one")), optionElement(Text("two")), optionElement(Text("three")))
	doc.Body().Append(Div(choice), P(Text("after")))
	openSelect(t, doc, win, w, choice)
	before := repaintsIn(w)

	at := doc.Scroll(doc.HTML())
	doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, at.Y-100))
	w.RunFrames(1)

	assert.Equal(t, before+1, repaintsIn(w), "the list, drawn apart in its gap, moves only with a whole paint")
	assert.False(t, doc.replay.replayedLast)
}

func TestAScrollOfTheViewportAndAScrollerInOneFramePaintsWhole(t *testing.T) {
	checked(t)
	doc := usualDocument(ScrollingViewport(), sheetText(`body { margin: 0 } p { margin: 0; height: 30px }
		.scroll { overflow: auto; height: 60px; position: relative; z-index: 1 } .scroll > div { height: 500px }`))
	inner := Div(Class("scroll"), Div(P(Text("inside")), P(Text("the scroller")), P(Text("further"))))
	doc.Body().Append(inner)
	for i := range 100 {
		doc.Body().Append(P(Text(fmt.Sprintf("row %d of the page", i))))
	}
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	before := repaintsIn(w)

	doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 37))
	doc.setScroll(doc.scroller(inner), geom.V2(0, 40))
	w.RunFrames(1)

	assert.Equal(t, before+1, repaintsIn(w), "the scroller's content moved: a placed frame would show it where it was")
	assert.False(t, doc.replay.replayedLast)
}
