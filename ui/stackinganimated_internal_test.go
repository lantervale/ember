package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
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
				at := test.Box()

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
