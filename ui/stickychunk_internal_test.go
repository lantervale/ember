package ui

import (
	"fmt"
	"math"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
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
	doc := usualDocument(ScrollingViewport(), sheetText(sheet))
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
	doc := usualDocument(ScrollingViewport(), sheetText(`body { margin: 0 } p { margin: 0; height: 30px }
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

// slidingPage is a Document with a box that slides by a transition of its
// transform alone, over a paragraph, in a 300 by 200 window, settled.
func slidingPage(t *testing.T, sheet string) (*Document, *Node, *platform.Window, *world.World) {
	t.Helper()
	doc := usualDocument(sheetText(`body { margin: 0 }
		.m { position: relative; width: 100px; height: 40px; background: #246 } ` + sheet))
	mover := Div(Class("m"))
	doc.Body().Append(mover, P(Text("below the slide")))
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)

	return doc, mover, win, w
}

func TestATransitionOfATransformAloneReplaysItsContextPlaced(t *testing.T) {
	doc, mover, win, w := slidingPage(t, `.m { transition: transform 1s linear }`)
	before := repaintsIn(w)

	mover.SetAttr("style", "transform: translateX(60px)")
	w.RunFrames(1)
	assert.Equal(t, before+1, repaintsIn(w), "the restyle paints once")
	w.RunFrames(5)
	started := repaintsIn(w)
	w.RunFrames(15)

	assert.Equal(t, started, repaintsIn(w), "every frame of the slide replays")
	assert.True(t, doc.replay.replayedLast)
	front := draw.FrontFor(w, win)
	var moved int
	for _, r := range front.Refs {
		if r.Placement.Offset.X > 0 {
			moved++
			assert.InDelta(t, math.Round(float64(r.Placement.Offset.X)), r.Placement.Offset.X, 1e-3,
				"a whole-pixel translation at this frame")
		}
	}
	assert.Equal(t, 1, moved, "the sliding context placed by its translation")
	assert.Empty(t, front.Vertices, "nothing painted")
}

func TestATransitionOfATransformAndAColourDrawsItsContextAgain(t *testing.T) {
	_, mover, win, w := slidingPage(t, `.m { transition: transform 1s linear, background-color 1s linear }`)

	mover.SetAttr("style", "transform: translateX(60px); background: #c33")
	w.RunFrames(21)

	front := draw.FrontFor(w, win)
	for _, r := range front.Refs {
		assert.Zero(t, r.Placement.Offset.X, "nothing placed by a translation")
	}
	assert.NotEmpty(t, front.Vertices, "the context is drawn again, its colour moving too")
}

func TestAFrameNamesTheElementsCSSRestyledAndClearsThemOnceDrawn(t *testing.T) {
	doc := usualDocument(sheetText(`.on { color: red }`))
	a, b := Div(), Div()
	doc.Body().Append(a, b)
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)
	require.Empty(t, doc.changes.nodes, "a drawn frame clears them")

	a.AddClass("on")
	doc.Layout(geom.V2(300, 200))

	assert.Equal(t, []*dom.Node{a}, doc.changes.nodes)
	assert.False(t, doc.changes.laid, "a colour lays nothing out")
	w.RunFrames(1)
	assert.Empty(t, doc.changes.nodes)
}

// cardPage is a Document of a raised card holding a link, over a paragraph
// and a bare link, in a 300 by 200 window, settled; the sheet is added.
func cardPage(t *testing.T, sheet string) (*Document, *Node, *Node, *platform.Window, *world.World) {
	t.Helper()
	doc := usualDocument(sheetText(`body { margin: 0 } .card { position: relative; z-index: 0; width: 200px; height: 60px }
		a { color: #246 } a:hover { color: #c33 } ` + sheet))
	inCard := A(Text("in the card"))
	bare := A(Text("bare below"))
	doc.Body().Append(Div(Class("card"), inCard), P(Text("a paragraph")), P(bare))
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 190))
	w.RunFrames(3)

	return doc, inCard, bare, win, w
}

func rebuiltIn(w *world.World) int {
	for _, c := range w.Stats().Counted() {
		if c.Name == replayedRebuilt {
			return c.N
		}
	}
	return 0
}

func TestAHoverInsideAStackingContextDrawsThatChunkAlone(t *testing.T) {
	doc, inCard, _, win, w := cardPage(t, ``)
	before, rebuilt := repaintsIn(w), rebuiltIn(w)

	hoverOver(win, inCard)
	w.RunFrames(1)

	assert.Equal(t, before, repaintsIn(w), "no whole paint")
	assert.Equal(t, rebuilt+1, rebuiltIn(w), "the card's chunk drawn again, the rest replayed")
	assert.True(t, doc.replay.replayedLast)
	front := draw.FrontFor(w, win)
	assert.NotEmpty(t, front.Refs, "the page by reference")
	assert.NotEmpty(t, front.Vertices, "the card drawn")
	w.RunFrames(1)
	assert.Equal(t, rebuilt+1, rebuiltIn(w), "then the fresh card is drawn by reference")
	assert.Empty(t, draw.FrontFor(w, win).Vertices)
}

func TestAHoverOutsideEveryStackingContextPaintsWhole(t *testing.T) {
	_, _, bare, win, w := cardPage(t, ``)
	before, rebuilt := repaintsIn(w), rebuiltIn(w)

	hoverOver(win, bare)
	w.RunFrames(1)

	assert.Equal(t, before+1, repaintsIn(w), "the bare link lies in the page itself")
	assert.Equal(t, rebuilt, rebuiltIn(w))
}

func TestATransitionInsideAStackingContextRebuildsItsChunkEachFrame(t *testing.T) {
	_, inCard, _, win, w := cardPage(t, `a { transition: color 100ms linear }`)
	before, rebuilt := repaintsIn(w), rebuiltIn(w)

	hoverOver(win, inCard)
	w.RunFrames(12)

	assert.Equal(t, before, repaintsIn(w), "no whole paint through the transition")
	assert.GreaterOrEqual(t, rebuiltIn(w)-rebuilt, 7,
		"the card drawn again while its link's colour moves, and once it stops")
	after := rebuiltIn(w)
	w.RunFrames(3)
	assert.Equal(t, after, rebuiltIn(w), "still: replayed by reference")
}

func TestAChangeThatMovesABoxOutsideItsChunkPaintsWhole(t *testing.T) {
	_, inCard, _, win, w := cardPage(t, `.card { height: auto } a:hover { font-size: 40px }`)
	before, rebuilt := repaintsIn(w), rebuiltIn(w)

	hoverOver(win, inCard)
	w.RunFrames(1)

	assert.Equal(t, before+1, repaintsIn(w),
		"the card grew and the paragraph below it moved: layout wrote a box of the page itself, which no chunk owns")
	assert.Equal(t, rebuilt, rebuiltIn(w))
}

// hoverOver puts the window's pointer at the middle of n's box.
func hoverOver(win *platform.Window, n *Node) {
	b := n.Box()
	win.Input().SetMouse(geom.V2(b.X+b.W/2, b.Y+b.H/2))
}

// longPlainPage is a page of plain paragraphs over several bands of 256
// points, each with a link, scrolled to its middle: a flow with no stacking
// context, cut into slabs. It returns the link in view and the paragraphs.
func longPlainPage(t *testing.T) (*Document, *Node, *platform.Window, *world.World) {
	t.Helper()
	doc := usualDocument(ScrollingViewport(), sheetText(`body { margin: 0 } p { margin: 0; height: 50px }
		a { color: #246 } a:hover { color: #c33 }`))
	var middle *Node
	for i := range 60 {
		link := A(Text("a link"))
		if i == 30 {
			middle = link
		}
		doc.Body().Append(P(Text("paragraph "), link))
	}
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 190))
	w.RunFrames(2)
	ScrollTo(doc, doc.HTML(), geom.V2(0, 1400))
	w.RunFrames(3)

	return doc, middle, win, w
}

func TestAHoverInALongPlainFlowDrawsAgainItsSlabAlone(t *testing.T) {
	doc, link, win, w := longPlainPage(t)
	before, rebuilt := repaintsIn(w), rebuiltIn(w)
	whole := len(draw.FrontFor(w, win).Flat().Vertices)

	hoverOver(win, link)
	w.RunFrames(1)

	assert.Equal(t, before, repaintsIn(w), "no whole paint")
	assert.Equal(t, rebuilt+1, rebuiltIn(w), "the slab round the link drawn again, the rest replayed")
	assert.True(t, doc.replay.replayedLast)
	front := draw.FrontFor(w, win)
	assert.NotEmpty(t, front.Refs, "the other slabs by reference")
	assert.NotEmpty(t, front.Vertices, "the slab drawn")
	assert.Less(t, len(front.Vertices), whole/2, "a band of 256 of a paint three screens of 200 tall")
	assert.Equal(t, whole, len(front.Flat().Vertices), "the frame shows what a whole paint would")
}

// TestTheSlabsOfATurnedBoxScrollWithThePage has the flow in slabs under the transform of its
// own box, in the page and in a dialog of the top layer.
func TestTheSlabsOfATurnedBoxScrollWithThePage(t *testing.T) {
	for name, modal := range map[string]bool{"in the page": false, "in a dialog": true} {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
			doc := usualDocument(ScrollingViewport(), sheetText(`
				body { margin: 0; }
				p { margin: 0; height: 50px; }
				.turned { width: 200px; margin: 0; transform: scale(1.2) translateY(30px); background: #ddd; }
				dialog { position: absolute; top: 0; }
				a:hover { color: red; }
			`))
			var link *Node
			held := make([]Arg, 0, 20)
			for i := range 20 {
				a := A(Text("a link"))
				if i == 5 {
					link = a
				}
				held = append(held, P(Text("paragraph "), a))
			}
			turned := Div(held...)
			if modal {
				turned = Dialog(held...)
			}
			turned.AddClass("turned")
			doc.Body().Append(turned)
			for range 30 {
				doc.Body().Append(P(Text("after")))
			}
			if modal {
				doc.ShowModal(turned)
			}
			win := platform.NewWindow(platform.Size(300, 260))
			win.Add(doc)
			w := ember.New().AddEntities(win)
			away := geom.V2(295, 255)
			win.Input().SetMouse(away)
			w.RunFrames(3)

			for _, y := range []float32{60, 110, 90} {
				ScrollTo(doc, doc.HTML(), geom.V2(0, y))
				w.RunFrames(2)
				hoverOver(win, link)
				w.RunFrames(2)
				win.Input().SetMouse(away)
				w.RunFrames(2)
			}
		})
	}
}
