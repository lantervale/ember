package ui

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/lantervale/ember/world"
)

// wheeledPage is a page of rows in a 400 by 300 window, the pointer over it, run until it settles.
func wheeledPage(t *testing.T, sheet string, rows int) (*Document, *platform.Window, *world.World) {
	t.Helper()
	page := usualDocument(ScrollingViewport(), sheetText(`
		body { margin: 0; }
		p { margin: 0; height: 30px; }
	`+sheet))
	for i := range rows {
		page.Body().Append(P(Text(fmt.Sprintf("row %d of the page", i))))
	}

	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(page)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(200, 150))
	w.RunFrames(4)

	return page, win, w
}

// checkKept fails t at a kept frame that shows other than a whole paint would.
func checkKept(t *testing.T) {
	t.Helper()
	t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
}

func TestATrackpadsTurnMovesThePageDrawnAhead(t *testing.T) {
	checkKept(t)
	page, win, w := wheeledPage(t, "p { height: 9000px; }", 3)
	before := repaintsIn(w)

	for range 20 {
		win.Input().AddPreciseWheel(geom.V2(0, 1))
		w.RunFrames(1)
	}

	assert.InDelta(t, 200, page.Scroll(page.HTML()).Y, 0.01, "ten points a turn")
	assert.Equal(t, before, repaintsIn(w), "within a screen of where it was drawn")
}

func TestAWheelThatTurnsNothingPaintsNothing(t *testing.T) {
	checkKept(t)
	_, win, w := wheeledPage(t, "", 2)
	before := repaintsIn(w)

	for range 5 {
		win.Input().AddPreciseWheel(geom.V2(0, 1))
		w.RunFrames(1)
	}

	assert.Equal(t, before, repaintsIn(w))
}

func TestAWheelThatTurnsABoxOfThePageShowsIt(t *testing.T) {
	checkKept(t)
	page, win, w := wheeledPage(t, `
		.list { height: 300px; overflow: auto; }
		.long { height: 900px; background: linear-gradient(red, blue); }
	`, 0)
	page.Body().Append(Div(Class("list"), Div(Class("long"))))
	w.RunFrames(3)
	was := drawing(w, win)

	win.Input().AddPreciseWheel(geom.V2(0, 3))
	w.RunFrames(1)

	assert.NotEqual(t, was, drawing(w, win), "in the frame of the turn")
}

func TestAWheelThatStepsANumberShowsIt(t *testing.T) {
	checkKept(t)
	page, win, w := wheeledPage(t, "input { display: block; width: 400px; height: 300px; box-sizing: border-box; }", 0)
	field := Input(Type("number"), Value("5"))
	page.Body().Append(field)
	page.Focus(field)
	w.RunFrames(3)
	was := drawing(w, win)

	win.Input().AddWheel(geom.V2(0, 1))
	w.RunFrames(1)

	assert.Equal(t, "6", page.Value(field))
	assert.NotEqual(t, was, drawing(w, win), "in the frame of the turn")
}
