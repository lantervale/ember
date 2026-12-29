package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestWhatItsStateDarkensIsDrawnAgainBesideAnotherChange takes the pointer from a link that a rule
// colours to a thing that no rule does, and back: both change in one frame, each in a stacking
// context of its own.
func TestWhatItsStateDarkensIsDrawnAgainBesideAnotherChange(t *testing.T) {
	slider := func() (*Node, geom.Vec2) {
		n := Input(Attr("type", "range"))

		return n, geom.Vec2{}
	}
	list := func() (*Node, geom.Vec2) {
		n := Div(Class("list"), Div(Class("tall")))
		const barsMiddle = 92

		return n, geom.V2(barsMiddle, 0)
	}

	for name, thing := range map[string]func() (*Node, geom.Vec2){"a slider": slider, "a scrollbar": list} {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
			link := A(Text("link"))
			n, aside := thing()
			d := usualDocument(ScrollingViewport(), sheetText(`
				body { margin: 0; }
				.card { position: relative; z-index: 0; padding: 4px; }
				.list { width: 200px; height: 60px; overflow: auto; }
				.tall { height: 300px; }
				a { display: inline-block; position: relative; z-index: 1; }
				a:hover { color: red; }
			`))
			d.Body().Append(Div(Class("card"), link), Div(Class("card"), n))
			win := platform.NewWindow(platform.Size(300, 260))
			win.Add(d)
			w := ember.New().AddEntities(win)
			win.Input().SetMouse(geom.V2(150, 250))
			w.RunFrames(3)

			for range 2 {
				hoverOver(win, link)
				w.RunFrames(3)
				win.Input().SetMouse(dom.BorderBoxOf(n).Center().Add(aside))
				w.RunFrames(3)
			}
		})
	}
}
