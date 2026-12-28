package ui

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestWhatATransformedElementDrawsLiveScrollsWithThePage scrolls a page with an iframe or
// a focused field that has a transform of its own: what is drawn again in it at each
// frame moves by the scroll, as the element does.
func TestWhatATransformedElementDrawsLiveScrollsWithThePage(t *testing.T) {
	framed := func() *Node {
		page := usualDocument(ScrollingViewport(), sheetText(`body { margin: 0; }`))
		for i := range 20 {
			page.Body().Append(P(Text(fmt.Sprintf("row %d", i))))
		}

		return Iframe(page)
	}
	field := func() *Node { return Input(Attr("value", "some words")) }
	area := func() *Node { return Textarea(Text("some words")) }

	live := map[string]func() *Node{"iframe": framed, "field": field, "area": area}
	for name, element := range live {
		for _, transform := range []string{"scale(0.8)", "rotate(8deg)", "translate(9px, 7px) skewX(10deg)"} {
			t.Run(name+" "+transform, func(t *testing.T) {
				t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
				n := element()
				n.AddClass("turned")
				d := usualDocument(ScrollingViewport(), sheetText(`
					body { margin: 0; }
					.turned { display: block; width: 200px; height: 120px; margin: 10px; border: 1px solid; }
					.turned { transform: `+transform+`; }
					.room { height: 900px; }
				`))
				d.Body().Append(n, Div(Class("room")))
				win := platform.NewWindow(platform.Size(300, 260))
				win.Add(d)
				w := ember.New().AddEntities(win)
				win.Input().SetMouse(geom.V2(290, 250))
				w.RunFrames(3)
				if name != "iframe" {
					d.Focus(n)
					w.RunFrames(2)
				}

				for _, y := range []float32{9, 18, 30, 4} {
					ScrollTo(d, d.HTML(), geom.V2(0, y))
					w.RunFrames(2)
				}
			})
		}
	}
}
