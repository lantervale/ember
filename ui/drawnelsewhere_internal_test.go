package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAContextDrawnAgainAwayFromThePaintIsWholeWhereItComesIn changes a box while the page stands
// nearly a screen above where it was painted, and scrolls past there the other way: the box lies
// further from where it was drawn again than a screen, though the page does not from its paint.
func TestAContextDrawnAgainAwayFromThePaintIsWholeWhereItComesIn(t *testing.T) {
	const paintedAt, changedAt, shownAt = 400, 170, 440
	for _, style := range []string{
		"transform: rotate(4deg)",
		"transform: translate(3px, 2px)",
		"position: relative; z-index: 1",
	} {
		t.Run(style, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
			changing := P(Text("changes"))
			box := Div(Attr("style", style), changing)
			for range 12 {
				box.Append(P(Text("a line of the box")))
			}
			d := usualDocument(ScrollingViewport(), sheetText(`
				body, p { margin: 0; }
				.before { height: 560px; }
				.after { height: 700px; }
				.changed { color: blue; }
			`))
			d.Body().Append(Div(Class("before")), box, Div(Class("after")))
			win := platform.NewWindow(platform.Size(300, 240))
			win.Add(d)
			w := ember.New().AddEntities(win)
			win.Input().SetMouse(geom.V2(150, 230))
			w.RunFrames(3)
			scroll := func(to float32) {
				ScrollTo(d, d.HTML(), geom.V2(0, to))
				w.RunFrames(3)
			}

			scroll(paintedAt)
			scroll(changedAt)
			changing.AddClass("changed")
			w.RunFrames(3)
			scroll(shownAt)
		})
	}
}
