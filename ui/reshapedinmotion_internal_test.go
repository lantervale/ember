package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAScaledBoxInOneThatMovesIsDrawnAsAWholePaintHasIt runs a transform with a scaled box at a
// part of a pixel in it, each frame held to a whole paint: the box is put on a pixel from where the
// one round it stands now, not from where that stood when it was painted.
func TestAScaledBoxInOneThatMovesIsDrawnAsAWholePaintHasIt(t *testing.T) {
	for name, motion := range map[string]string{
		"a transition to a scale": `.on .outer { transform: scale(1.5); }`,
		"a transition to a move":  `.on .outer { transform: translate(7.3px, 3.1px); }`,
		"a transition to a turn":  `.on .outer { transform: rotate(9deg); }`,
		"a move that turns into a scale": `
			.outer { transform: translate(3.4px, 1.2px); }
			.on .outer { transform: translate(9px, 4px) scale(1.2); }
		`,
		"an animation": `
			@keyframes grow { to { transform: scale(1.4); } }
			.on .outer { animation: grow 0.2s linear infinite alternate; }
		`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) {
				t.Error("a kept frame is not a whole one: " + what[:min(len(what), 200)])
			}))
			doc := usualDocument(ScrollingViewport(), sheetText(`
				body { margin: 0; }
				.outer { position: absolute; top: 40.3px; left: 40.3px; transition: transform 0.1s linear; }
				.inner { width: 60px; height: 20px; margin: 0.4px; transform: scale(1.1); background: teal; }
			`+motion))
			page := Div(Div(Class("outer"), Div(Class("inner"), Text("word"))))
			doc.Body().Append(page)
			win := platform.NewWindow(platform.Size(300, 260))
			win.Add(doc)
			w := ember.New().AddEntities(win)
			w.RunFrames(3)

			page.AddClass("on")
			w.RunFrames(12)
			ScrollTo(doc, doc.HTML(), geom.V2(0, 5))
			page.RemoveClass("on")
			w.RunFrames(12)
		})
	}
}
