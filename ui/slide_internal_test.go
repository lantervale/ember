package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
)

// shownOf is where the gradient of a frame shows in a window of 400 by 200: what is drawn of
// it, in its clip.
func shownOf(f *draw.List) geom.Rect {
	var shown geom.Rect
	for _, b := range f.Batches {
		if !b.Gradient {
			continue
		}
		seen := geom.Rect{W: 400, H: 200}
		if b.Clipped {
			seen = draw.Intersect(seen, b.Clip)
		}
		lo, hi := geom.V2(400, 200), geom.Vec2{}
		for _, i := range f.Indices[b.First : b.First+b.Count] {
			at := f.Vertices[i].Pos
			lo = geom.V2(min(lo.X, at.X), min(lo.Y, at.Y))
			hi = geom.V2(max(hi.X, at.X), max(hi.Y, at.Y))
		}
		shown = draw.Intersect(geom.Rect{X: lo.X, Y: lo.Y, W: hi.X - lo.X, H: hi.Y - lo.Y}, seen)
	}

	return shown
}

func slidden(sheet string, body func(moved *Node) *Node, frames int) geom.Rect {
	d := usualDocument(ScrollingViewport(), sheetText(`
		body { margin: 0; }
		.moved { background: linear-gradient(red, blue); transition: transform 0.3s linear; }
	`+sheet))
	moved := Div(Class("moved"))
	d.Body().Append(body(moved))
	win := platform.NewWindow(platform.Size(400, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	moved.AddClass("on")
	w.RunFrames(frames)

	return shownOf(draw.FrontFor(w, win).Flat())
}

// TestATrackSlidesBehindTheEdgesOfItsBox has a track of three slides move in a box as wide as
// one: at each frame it shows in the whole box, and nowhere else.
func TestATrackSlidesBehindTheEdgesOfItsBox(t *testing.T) {
	const sheet = `
		.box { width: 100px; height: 40px; margin: 30px; overflow: hidden; }
		.moved { width: 300px; height: 40px; }
		.moved.on { transform: translateX(-200px); }
	`
	inBox := func(moved *Node) *Node { return Div(Class("box"), moved) }

	for _, frames := range []int{1, 4, 9, 15} {
		assert.Equal(t, geom.Rect{X: 30, Y: 30, W: 100, H: 40}, slidden(sheet, inBox, frames), "after %d frames", frames)
	}
}

// TestAMenuSlidesInFromOutsideTheWindow has a menu that stands left of the window come in.
func TestAMenuSlidesInFromOutsideTheWindow(t *testing.T) {
	const sheet = `
		.moved { width: 120px; height: 200px; transform: translateX(-120px); }
		.moved.on { transform: none; }
	`
	alone := func(moved *Node) *Node { return moved }

	for _, frames := range []int{4, 9, 15} {
		shown := slidden(sheet, alone, frames)

		assert.Zero(t, shown.X, "from the window's edge, after %d frames", frames)
		assert.InDelta(t, 120*float32(frames-1)/18, shown.W, 14, "after %d frames", frames)
	}
}
