package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/world"
)

// scaledPage is a page of text and a button, with a frame holding a
// page of its own, shown in a 400×300 window at render scale f.
func scaledPage(f float32, clicked *int) (*Document, *Document, *platform.Window, *world.World) {
	child := usualDocument(sheetText(`body { margin: 0; background: #def; }`))
	child.Body().Append(P(Text("in the frame")))
	d := usualDocument(RenderScale(f), sheetText(`body { margin: 0; background: #fff; }
button { position: absolute; left: 200px; top: 150px; width: 80px; height: 40px; }
iframe { width: 120px; height: 60px; border: 0; }`))
	d.Body().Append(P(Text("Words of a page")), Iframe(child), Button(Text("go"), OnClick(func() { *clicked++ })))
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)
	return d, child, win, w
}

// A Document at a render scale under 1 is painted at that fraction of
// its window's pixels, text and pictures rasterized there, then
// stretched smooth over the window; the pointer stays in the window's
// points.
func TestADocumentAtARenderScaleDrawsAtThatFractionOfThePixels(t *testing.T) {
	clicked := 0
	d, child, win, w := scaledPage(0.5, &clicked)
	full := win.ContentScale()
	assert.InDelta(t, full*0.5, d.fonts.Scale(), 1e-6, "glyphs at half the pixels")
	assert.InDelta(t, full*0.5, child.fonts.Scale(), 1e-6, "and the frame's")
	assert.InDelta(t, 0.5, d.RenderScale(), 1e-6)

	passes := draw.PassesFor(w, win)
	require.NotEmpty(t, passes)
	page := passes[len(passes)-1]
	px := win.FramebufferSize()
	if px.X == 0 {
		px = win.Size()
	}
	assert.Equal(t, [2]int{int(px.X / 2), int(px.Y / 2)}, [2]int{page.Width, page.Height})
	assert.Equal(t, geom.V2(400, 300), page.Screen)
	assert.Equal(t, render.FilterLinear, page.Target.Filter)
	front := draw.FrontFor(w, win)
	require.NotEmpty(t, front.Batches)
	assert.Equal(t, page.Target, front.Batches[0].Image(), "the window shows the page's picture")

	win.Input().SetMouse(geom.V2(240, 170))
	w.RunFrames(1)
	win.Input().SetMouseButton(input.MouseLeft, true)
	w.RunFrames(1)
	win.Input().SetMouseButton(input.MouseLeft, false)
	w.RunFrames(2)
	assert.Equal(t, 1, clicked, "a click at the button's points reaches it")
}

// SetRenderScale takes effect at the next frame; 1 draws the page
// straight onto the window again, as a Document without the option.
func TestARenderScaleChangesAtTheNextFrame(t *testing.T) {
	clicked := 0
	d, _, win, w := scaledPage(1, &clicked)
	full := win.ContentScale()
	none := len(draw.PassesFor(w, win))
	assert.InDelta(t, full, d.fonts.Scale(), 1e-6)

	d.SetRenderScale(0.75)
	w.RunFrames(1)
	assert.InDelta(t, full*0.75, d.fonts.Scale(), 1e-6)
	assert.Len(t, draw.PassesFor(w, win), none+1, "the page's own picture")

	d.SetRenderScale(1)
	w.RunFrames(1)
	assert.InDelta(t, full, d.fonts.Scale(), 1e-6)
	assert.Len(t, draw.PassesFor(w, win), none)
}

// A render scale out of (0, 1] is 1.
func TestARenderScaleIsAFraction(t *testing.T) {
	d := usualDocument()
	for _, f := range []float32{0, -1, 1.5} {
		d.SetRenderScale(f)
		assert.InDelta(t, 1, d.RenderScale(), 1e-6, "%v", f)
	}
	d.SetRenderScale(0.5)
	assert.InDelta(t, 0.5, d.RenderScale(), 1e-6)
}

// A settled page at a render scale replays its last paint into its
// picture, as one drawn onto the window does.
func TestAPageAtARenderScaleReplaysOnceSettled(t *testing.T) {
	clicked := 0
	_, _, win, w := scaledPage(0.5, &clicked)
	w.RunFrames(3)
	before := repaintsIn(w)
	shown := drawing(w, win)
	w.RunFrames(5)
	assert.Equal(t, before, repaintsIn(w), "no frame repaints the page")
	assert.Equal(t, shown, drawing(w, win))
}
