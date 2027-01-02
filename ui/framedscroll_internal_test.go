package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/lantervale/ember/world"
)

// framedPage is a page of 60 rows with a sheet of its own, some of its rows of the class
// apart and longer than their height.
func framedPage(sheet string) *Document {
	page := usualDocument(ScrollingViewport(), sheetText(`
		body { margin: 0; }
		p { margin: 0; height: 30px; }
	`+sheet))
	for i := range 60 {
		row := P(Text(fmt.Sprintf("row %d of the page", i)))
		if i%7 == 3 {
			row.AddClass("apart")
			row.Append(Div(Text("more of it")), Div(Text("and more")))
		}
		page.Body().Append(row)
	}

	return page
}

// framingIn shows page in an iframe of a box, on a page that scrolls, in a 300 by 260 window.
func framingIn(sheet string, page *Document) (*Document, *Node, *platform.Window, *world.World) {
	host := usualDocument(ScrollingViewport(), sheetText(`
		body { margin: 0; }
		iframe { display: block; border: 0; width: 200px; height: 150px; margin: 10px; }
		.room { height: 600px; }
	`+sheet))
	around := Div(Class("around"), Iframe(page), Div(Text("after")))
	host.Body().Append(around, Div(Class("room")))
	win := platform.NewWindow(platform.Size(300, 260))
	win.Add(host)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 250))
	w.RunFrames(3)

	return host, around, win, w
}

// scrollAtRest scrolls page a little in as many frames as say that it is at rest, which has it drawn
// a screen ahead where its iframe lets it.
func scrollAtRest(w *world.World, page *Document) {
	for i := range leastRest {
		ScrollTo(page, page.HTML(), geom.V2(0, float32(i+1)))
		w.RunFrames(1)
	}
}

// TestAFramedPageScrollsAsAWholePaintOfIt scrolls a page in an iframe, the page round it and
// the box round the iframe in turn, in frames cut, moved and drawn apart in many ways: each
// frame shows what a page painted there does. The page scrolls alone first, as an iframe that the
// window's edge cuts has its page painted each time.
func TestAFramedPageScrollsAsAWholePaintOfIt(t *testing.T) {
	pages := map[string]string{
		"plain":            "",
		"sticky":           ".apart { position: sticky; top: 0; background: #ff0; }",
		"fixed":            ".apart { position: fixed; top: 10px; left: 20px; background: #ff0; }",
		"faint":            ".apart { opacity: 0.5; }",
		"a context":        ".apart { position: relative; z-index: 1; background: #0ff; }",
		"blurred":          ".apart { filter: blur(2px); background: #0ff; }",
		"turned":           ".apart { transform: rotate(5deg); background: #0ff; }",
		"fixed background": "body { background: linear-gradient(red, blue) fixed; }",
		"scrollers":        ".apart { overflow: auto; height: 50px; }",
	}
	frames := map[string]string{
		"plain":               "",
		"rounded":             "iframe { border-radius: 20px; }",
		"half outside":        "iframe { margin-left: 180px; }",
		"in a border":         "iframe { border: 7px solid red; padding: 5px; }",
		"moved":               "iframe { transform: translate(13px, 9px); }",
		"scaled":              "iframe { transform: scale(0.5); }",
		"turned":              "iframe { transform: rotate(8deg); }",
		"faint":               "iframe { opacity: 0.6; }",
		"blurred":             "iframe { filter: blur(1px); }",
		"zoomed":              "iframe { zoom: 1.5; }",
		"cut":                 ".around { overflow: hidden; width: 150px; height: 90px; }",
		"in a scroller":       ".around { overflow: auto; height: 120px; }",
		"in a round scroller": ".around { overflow: auto; height: 120px; border-radius: 30px; }",
		"in a turned box":     ".around { transform: rotate(6deg); }",
		"in a moving box": `
			@keyframes go { to { transform: translate(40px, 30px); } }
			.around { animation: go 1s linear infinite; }`,
		"across the low edge":  ".around { margin-top: 200px; }",
		"in a box of its size": ".around { overflow: hidden; width: 220px; height: 170px; }",
	}
	for frame, round := range frames {
		for inside, sheet := range pages {
			t.Run(frame+", "+inside, func(t *testing.T) {
				t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
				page := framedPage(sheet)
				host, around, _, w := framingIn(round, page)
				scrollAtRest(w, page)
				for _, y := range []float32{0, 37, 20.5, 300} {
					ScrollTo(page, page.HTML(), geom.V2(0, y))
					w.RunFrames(2)
				}

				for i, y := range []float32{0, 37, 20.5, 300} {
					ScrollTo(page, page.HTML(), geom.V2(0, y))
					w.RunFrames(2)
					ScrollTo(host, host.HTML(), geom.V2(0, float32(i*19)))
					w.RunFrames(2)
					if strings.Contains(round, "overflow") {
						ScrollTo(host, around, geom.V2(0, float32(i*13)))
						w.RunFrames(2)
					}
				}
			})
		}
	}
}

func TestAFrameInAFrameScrollsAsAWholePaintOfIt(t *testing.T) {
	for _, round := range []string{"", "iframe { border-radius: 20px; }"} {
		t.Run(round, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
			inner := framedPage(".apart { opacity: 0.5; }")
			middle := framedPage("iframe { display: block; border: 0; width: 120px; height: 90px; }")
			middle.Body().InsertBefore(Iframe(inner), middle.Body().Children()[0])
			host, _, _, w := framingIn(round, middle)
			scrollAtRest(w, inner)
			scrollAtRest(w, middle)

			for i, y := range []float32{0, 37, 20.5, 140, 0} {
				ScrollTo(inner, inner.HTML(), geom.V2(0, y))
				w.RunFrames(2)
				ScrollTo(middle, middle.HTML(), geom.V2(0, float32(i*11)))
				w.RunFrames(2)
				ScrollTo(host, host.HTML(), geom.V2(0, float32(i*5)))
				w.RunFrames(2)
			}
		})
	}
}

// TestAScrollOfAFramedPageDrawsNoneOfItAgain holds the figure: a page in an iframe sends the
// GPU as good as nothing for a scroll, once the first ones had it drawn a screen ahead.
func TestAScrollOfAFramedPageDrawsNoneOfItAgain(t *testing.T) {
	page := framedPage("")
	_, _, win, w := framingIn("", page)
	drawn := func() int { return len(draw.FrontFor(w, win).Vertices) }
	still := drawn()

	scrollAtRest(w, page)
	ahead := drawn()
	for y := range 4 {
		ScrollTo(page, page.HTML(), geom.V2(0, float32(30+8*(y+1))))
		w.RunFrames(1)
		assert.LessOrEqual(t, drawn(), 100, "the scrollbars, of %d vertices", still)
	}

	assert.Greater(t, ahead, still, "a screen ahead was drawn")
}

// TestAFramedPageThatChangesAsItScrollsIsDrawnAsItShows changes a page at each frame of its scroll,
// so no drawing a screen ahead would serve, then lets it rest.
func TestAFramedPageThatChangesAsItScrollsIsDrawnAsItShows(t *testing.T) {
	page := framedPage("")
	_, _, _, w := framingIn("", page)
	scrollTo := func(y int) {
		ScrollTo(page, page.HTML(), geom.V2(0, float32(y)))
		w.RunFrames(1)
	}
	rows := page.Body().Children()
	scrollAtRest(w, page)
	assert.True(t, page.replay.chunk.built, "the page was at rest")

	for i := range 6 {
		rows[i].SetAttr("style", "color: red")
		scrollTo(20 + 10*i)
		assert.False(t, page.replay.chunk.built, "change %d", i)
	}

	for i := range 2*leastRest - 1 {
		scrollTo(71 + i)
		assert.False(t, page.replay.chunk.built, "scroll %d", i)
	}
	scrollTo(80)
	assert.True(t, page.replay.chunk.built, "it is at rest again")
	painted := page.painted
	scrollTo(90)
	assert.Equal(t, painted, page.painted)
}

// scrollsUntilAhead is how many scrolls alone it takes for pace to have a page drawn ahead.
func scrollsUntilAhead(pace *scrollPace) int {
	scrolls := 1
	for !pace.paysAhead(false, repaintScrolled) {
		scrolls++
	}

	return scrolls
}

func TestADrawingAheadThatServedIsMadeAgain(t *testing.T) {
	var pace scrollPace
	assert.False(t, pace.paysAhead(false, repaintChanged))
	assert.Equal(t, leastRest, scrollsUntilAhead(&pace))

	pace.placed = worthAhead
	assert.True(t, pace.paysAhead(true, repaintChanged), "it was placed enough")
	pace.placed = worthAhead - 1
	assert.False(t, pace.paysAhead(true, repaintScrolled), "it was not")
}

func TestAChangeStartsTheCountOfScrollsAgain(t *testing.T) {
	var pace scrollPace
	for range leastRest - 1 {
		assert.False(t, pace.paysAhead(false, repaintScrolled))
	}

	assert.False(t, pace.paysAhead(false, repaintChanged))
	assert.Equal(t, leastRest, scrollsUntilAhead(&pace))
}

func TestEachDrawingAheadThatDidNotServeIsWaitedForTwiceAsLong(t *testing.T) {
	var pace scrollPace
	for _, want := range []int{8, 16, 32, 32} {
		pace.paysAhead(true, repaintChanged)
		assert.Equal(t, want, scrollsUntilAhead(&pace))
	}

	pace.placed = worthAhead
	assert.True(t, pace.paysAhead(true, repaintScrolled))
	pace.paysAhead(true, repaintChanged)
	assert.Equal(t, 2*leastRest, scrollsUntilAhead(&pace), "one that served has it start over")
}

// TestAPageItsIframeShowsNoMoreKeepsNoDrawing shows another page in its place, then it again.
func TestAPageItsIframeShowsNoMoreKeepsNoDrawing(t *testing.T) {
	page, other := framedPage(""), framedPage("")
	host, around, win, w := framingIn("", page)
	iframe := around.Children()[0]
	drawn := func() int { return len(draw.FrontFor(w, win).Flat().Vertices) }
	shown := drawn()
	scrollAtRest(w, page)
	assert.True(t, page.replay.chunk.built)
	ScrollTo(page, page.HTML(), geom.V2(0, 0))
	w.RunFrames(1)
	assert.NotNil(t, page.replay.last)

	host.SetFrame(iframe, other)
	w.RunFrames(2)

	assert.Nil(t, page.replay.last)
	assert.False(t, page.replay.live.Any())
	assert.False(t, page.replay.chunk.built)

	host.SetFrame(iframe, page)
	w.RunFrames(2)

	assert.Equal(t, shown, drawn())
	assert.NotNil(t, page.replay.last)
	assert.False(t, page.replay.chunk.built, "it is drawn ahead again once it scrolls at rest")
}

// TestWhatSlidesInAFrameIsCutByWhatIsRoundTheFrame slides a wide track in a page whose iframe
// is cut by a box smaller than itself: it ends at the box's edge at each frame. The check of
// kept frames has the page in the iframe painted each time, so what shows is read instead.
func TestWhatSlidesInAFrameIsCutByWhatIsRoundTheFrame(t *testing.T) {
	rounds := map[string]string{
		"cut":       ".around { overflow: hidden; width: 120px; height: 90px; }",
		"cut round": ".around { overflow: hidden; width: 120px; height: 90px; border-radius: 20px; }",
		"shaped":    ".around { width: 220px; clip-path: inset(0 100px 0 0); }",
	}
	for name, round := range rounds {
		t.Run(name, func(t *testing.T) {
			page := framedPage(`
				.track { width: 130px; height: 40px; margin: 5px; transition: transform 0.3s linear; }
				.track { background: linear-gradient(red, blue); }
				.track.on { transform: translateX(30px); }
			`)
			track := Div(Class("track"))
			page.Body().InsertBefore(track, page.Body().Children()[0])
			_, _, win, w := framingIn(round, page)
			track.AddClass("on")

			for range 20 {
				w.RunFrames(1)
				shown := shownOf(draw.FrontFor(w, win).Flat())
				assert.InDelta(t, 120, shown.X+shown.W, 0.01, "the edge of what is round the frame")
			}
		})
	}
}
