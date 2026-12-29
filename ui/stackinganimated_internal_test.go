package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAnElementStacksWhileItsAnimationWaits has an element over a positioned one that comes
// before it, from the delay of its animation to its end, whatever the value it shows.
func TestAnElementStacksWhileItsAnimationWaits(t *testing.T) {
	for declaration, stacks := range map[string]bool{
		"scale: 1": true, "rotate: 0deg": true, "translate: 0px": true, "transform: none": true, "opacity: 1": true,
		"filter: none": true, "backdrop-filter: none": true, "clip-path: none": true, "color: red": false,
	} {
		t.Run(declaration, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
			d := usualDocument(sheetText(`
				.below { position: absolute; width: 50px; height: 30px; }
				.test { width: 50px; height: 30px; }
				.moves { animation: moves 100ms 100ms; }
				@keyframes moves { from, to { ` + declaration + `; } }
			`))
			below, test := Div(Class("below")), Div(Class("test"))
			d.Body().Append(Div(below, test))
			win := platform.NewWindow(platform.Size(200, 200))
			win.Add(d)
			w := ember.New().AddEntities(win)
			onTop := func(frames int) bool {
				w.RunFrames(frames)
				at := d.BorderBox(test)

				return d.ElementAt(geom.V2(at.X+20, at.Y+10)) == test
			}

			assert.False(t, onTop(2), "still")
			test.AddClass("moves")
			assert.Equal(t, stacks, onTop(2), "in its delay")
			assert.Equal(t, stacks, onTop(7), "running")
			assert.False(t, onTop(30), "ended")
		})
	}
}

// TestAFadeLaysNothingOut starts and ends animations of what paint alone reads: that they
// have their element stack asks for no layout.
func TestAFadeLaysNothingOut(t *testing.T) {
	for _, declaration := range []string{"opacity: 1", "opacity: 0.5", "clip-path: none", "filter: none"} {
		d := usualDocument(sheetText(`
			.moves { animation: moves 50ms 50ms; }
			@keyframes moves { from, to { ` + declaration + `; } }
		`))
		test := Div(Text("text"))
		d.Body().Append(test)
		win := platform.NewWindow(platform.Size(200, 200))
		win.Add(d)
		w := ember.New().AddEntities(win)
		w.RunFrames(2)
		laid := d.placed

		test.AddClass("moves")
		w.RunFrames(20)

		assert.Equal(t, laid, d.placed, declaration)
	}
}

// TestRowsThatFadeTogetherAreStyledForNoneOfIt has many rows fade at once, after a delay: that
// they stack from its start to their end is styled at neither. A filter that shows is, as it
// holds the fixed boxes inside too.
func TestRowsThatFadeTogetherAreStyledForNoneOfIt(t *testing.T) {
	const rows = 200
	for _, declaration := range []string{"opacity: 0", "filter: none", "backdrop-filter: none", "clip-path: none"} {
		t.Run(declaration, func(t *testing.T) {
			d := usualDocument(sheetText(`
				.fades .row { animation: fades 100ms 100ms; }
				@keyframes fades { from { ` + declaration + `; } }
			`))
			list := Div()
			for range rows {
				list.Append(Div(Class("row"), Text("row")))
			}
			d.Body().Append(list)
			win := platform.NewWindow(platform.Size(200, 200))
			win.Add(d)
			w := ember.New().AddEntities(win)
			w.RunFrames(2)

			before := d.trans.Restyled()
			list.AddClass("fades")
			w.RunFrames(2)
			started := d.trans.Restyled()
			w.RunFrames(30)

			assert.LessOrEqual(t, started-before, rows+1, "the class alone")
			assert.Equal(t, started, d.trans.Restyled(), "as they run and end")
			assert.Same(t, dom.Data(dom.FirstChild(list)).Style, dom.Data(dom.FirstChild(list)).Shown, "over")
		})
	}
}

// TestAPausedAnimationLeavesThePageAtRest has the last drawing serve again, frame after frame,
// where an element stacks for an animation that does not move.
func TestAPausedAnimationLeavesThePageAtRest(t *testing.T) {
	for _, paused := range []string{"fades 1s 1s paused", "fades 1s -0.5s paused"} {
		d := usualDocument(sheetText(`
			.row { animation: ` + paused + `; }
			@keyframes fades { from { opacity: 0; } }
		`))
		d.Body().Append(Div(Class("row"), Text("row")))
		win := platform.NewWindow(platform.Size(200, 200))
		win.Add(d)
		w := ember.New().AddEntities(win)

		w.RunFrames(6)

		assert.True(t, d.replay.replayedLast, paused)
	}
}

// TestAnAnimationThatEndsWhileAnotherRunsShowsItsEnd ends the clip of an element that holds
// a box of a z-index, a fade still running after it: the element stacks no longer, so the
// box comes over what covered it, each frame held to a whole paint.
func TestAnAnimationThatEndsWhileAnotherRunsShowsItsEnd(t *testing.T) {
	animations := map[string]string{
		"clip-path": "from, to { clip-path: inset(0px); }",
		"opacity":   "from, to { opacity: 0.5; }",
	}
	for name, frames := range animations {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(string) { t.Error("a kept frame is not a whole one") }))
			d := usualDocument(sheetText(`
				@keyframes ends { ` + frames + ` }
				@keyframes fades { from { opacity: 0; } to { opacity: 1; } }
				body { margin: 0; }
				.ends { animation: ends 0.2s; }
				.in { position: relative; z-index: 1; height: 30px; background: red; }
				.over { position: relative; margin-top: -20px; height: 30px; background: blue; }
				.fades { animation: fades 5s; height: 30px; background: green; }
			`))
			ends := Div(Class("ends"), Div(Class("in")))
			over := Div(Class("over"))
			d.Body().Append(ends, over, Div(Class("fades")))
			win := platform.NewWindow(platform.Size(300, 200))
			win.Add(d)
			w := ember.New().AddEntities(win)

			w.RunFrames(3)
			assert.Equal(t, over, d.ElementAt(geom.V2(20, 20)), "covered as the animation runs")

			w.RunFrames(40)
			assert.NotEqual(t, over, d.ElementAt(geom.V2(20, 20)), "over it once ended")
		})
	}
}
