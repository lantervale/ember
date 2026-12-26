package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scrollerPage is a page holding one 200×120 box overflowing both ways, at
// (20, 20), with Chrome's classic bars, the pointer away from it.
func scrollerPage(t *testing.T, sheet string) (*platform.Window, *world.World) {
	t.Helper()
	doc := usualDocument(sheetText(`body { margin: 0 } .s { width: 200px; height: 120px; overflow: auto; margin: 20px }
		.c { width: 400px; height: 400px } ` + sheet))
	doc.Body().Append(Div(Class("s"), Div(Class("c"))))
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 190))
	w.RunFrames(3)

	return win, w
}

// drawsIn reports whether the window's drawing, what it draws by reference
// counted in, holds a vertex of colour c.
func drawsIn(w *world.World, win *platform.Window, c color.Color) bool {
	for _, v := range draw.FrontFor(w, win).Flat().Vertices {
		if v.Color == c {
			return true
		}
	}
	return false
}

func TestABoxWithNoScrollbarColorShowsChromesClassicBars(t *testing.T) {
	win, w := scrollerPage(t, ``)

	assert.True(t, drawsIn(w, win, color.Hex("#fafafa")), "the light track")
	assert.True(t, drawsIn(w, win, color.Hex("#c1c1c1")), "the gray thumb")
}

func TestABoxInADarkSchemeShowsChromesDarkClassicBars(t *testing.T) {
	win, w := scrollerPage(t, `.s { color-scheme: dark }`)

	assert.True(t, drawsIn(w, win, color.Hex("#2c2c2c")), "the dark track")
	assert.True(t, drawsIn(w, win, color.Hex("#6b6b6b")), "the thumb")
	assert.False(t, drawsIn(w, win, color.Hex("#fafafa")))
}

func TestThePointerOnAClassicThumbDrawsItDarker(t *testing.T) {
	win, w := scrollerPage(t, ``)
	require.False(t, drawsIn(w, win, color.Hex("#7d7d7d")))

	win.Input().SetMouse(geom.V2(212, 30))
	w.RunFrames(2)

	assert.True(t, drawsIn(w, win, color.Hex("#7d7d7d")), "the thumb under the pointer")

	win.Input().SetMouse(geom.V2(100, 60))
	w.RunFrames(2)

	assert.False(t, drawsIn(w, win, color.Hex("#7d7d7d")), "back at rest once the pointer leaves it")
}
