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

// TestWhatMovesInABoxIsCutWhereAWholePaintCutsIt moves a track in a box, or the box itself, in
// the other ways a transition has: each frame is held to a whole paint.
func TestWhatMovesInABoxIsCutWhereAWholePaintCutsIt(t *testing.T) {
	moves := map[string]string{
		"slides and grows":    ".moved.on { transform: translateX(-200px) scale(1.2); }",
		"slides and turns":    ".moved.on { transform: translateX(-200px) rotate(20deg); }",
		"slides by translate": ".moved { transition: translate 0.3s linear; } .moved.on { translate: -200px; }",
		"fades":               ".moved { transition: opacity 0.3s linear; } .moved.on { opacity: 0.2; }",
		"slides and fades": `
			.moved { transition: all 0.3s linear; }
			.moved.on { opacity: 0.2; transform: translateX(-200px); }`,
		"slides out of a turn": ".box { transform: rotate(5deg); } .moved.on { transform: translateX(-200px); }",
	}
	for name, move := range moves {
		for _, cut := range []string{"overflow: hidden", "overflow: hidden; border-radius: 9px", "clip-path: inset(0)"} {
			t.Run(name+", "+cut, func(t *testing.T) {
				held := kept.Held()
				t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))

				slidden(`
					.box { width: 100px; height: 40px; margin: 30px; `+cut+`; }
					.moved { width: 300px; height: 40px; }
				`+move, func(moved *Node) *Node { return Div(Class("box"), moved) }, 25)

				assert.Greater(t, kept.Held(), held+15, "its frames were held")
			})
		}
	}
}

// TestABoxThatSlidesTakesItsEdgesAlong moves the box itself, with a wide track in it.
func TestABoxThatSlidesTakesItsEdgesAlong(t *testing.T) {
	const sheet = `
		.moved { width: 100px; height: 40px; margin: 30px; overflow: hidden; }
		.moved.on { transform: translateX(180px); }
		.wide { width: 300px; height: 40px; }
	`
	holding := func(moved *Node) *Node {
		moved.Append(Div(Class("wide")))

		return moved
	}

	shown := slidden(sheet, holding, 10)

	assert.Equal(t, geom.Vec2{X: 100, Y: 40}, geom.V2(shown.W, shown.H))
	assert.InDelta(t, 120, shown.X, 12, "half way")
}

// TestWhatOnlyJustReachesOverAnEdgeIsCutByItAsItSlides has a child that sticks out of the edge
// of a turned box, inside the box's bounds, and a border image that stands out of its border.
func TestWhatOnlyJustReachesOverAnEdgeIsCutByItAsItSlides(t *testing.T) {
	pages := map[string]string{
		"a turned box": `
			.box { overflow: hidden; transform: rotate(5deg); width: 200px; height: 90px; margin: 20px; padding: 16px; }
			.moved { width: 120px; height: 40px; margin: 8px; }
			.moved.on { transform: translateX(12px); }
			.child { margin-left: -30px; width: 60px; height: 20px; background: green; }
		`,
		"a border image": `
			.box { overflow: hidden; width: 200px; height: 90px; margin: 20px; }
			.moved { width: 60px; height: 30px; margin: 20px; border: 4px solid; }
			.moved { border-image: linear-gradient(red, blue) 4 / 4px / 30px; }
			.moved.on { transform: translateX(12px); }
		`,
	}
	for name, sheet := range pages {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))

			slidden(sheet, func(moved *Node) *Node {
				moved.Append(Div(Class("child")))

				return Div(Class("box"), moved)
			}, 25)
		})
	}
}

// TestABorderImageShowsWhereItsBoxIsOutOfTheWindow has a box end ten points above the window,
// with a border image that stands out by thirty.
func TestABorderImageShowsWhereItsBoxIsOutOfTheWindow(t *testing.T) {
	d := usualDocument(sheetText(`
		div { position: absolute; top: -60px; left: 50px; width: 60px; height: 42px; border: 4px solid; }
		div { border-image: linear-gradient(red, blue) 4 / 4px / 30px; }
	`))
	d.Body().Append(Div())
	win := platform.NewWindow(platform.Size(400, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	lowest := float32(0)
	for _, v := range draw.FrontFor(w, win).Flat().Vertices {
		lowest = max(lowest, v.Pos.Y)
	}

	assert.InDelta(t, 20, lowest, 0.01)
}
