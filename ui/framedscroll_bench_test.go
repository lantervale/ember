package ui_test

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// BenchmarkAScrollFrameStraightOrFramed is a whole frame of a long page that scrolled 40
// points, as a wheel does: the page straight in its window, whose drawing is moved, and in a
// frame of the window's document, as light shows one.
func BenchmarkAScrollFrameStraightOrFramed(b *testing.B) {
	for _, framed := range []bool{false, true} {
		name := map[bool]string{false: "straight", true: "framed"}[framed]
		b.Run(name, func(b *testing.B) {
			size := geom.V2(1000, 700)
			page := usual.Document(ui.ScrollingViewport())
			for range 1000 {
				words := "A paragraph of an article, long enough to take two lines of the page it is on, with "
				page.Body().Append(html.P(ui.Text(words), html.A(ui.Attr("href", "#there"), ui.Text("a link")), ui.Text(" in it.")))
			}
			shown := page
			if framed {
				shown = usual.Document(css.CSS("body { margin: 0; } iframe { display: block; border: 0; width: 1000px; height: 700px; }"))
				shown.Body().Append(html.Iframe(page))
			}
			win := platform.NewWindow(platform.Size(int(size.X), int(size.Y)))
			win.Add(shown)
			w := ember.New().AddEntities(win)
			w.RunFrames(4)
			high := int(ui.ScrollSize(page, page.HTML()).Y - size.Y)
			drawn := 0

			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				ui.ScrollTo(page, page.HTML(), geom.V2(0, float32(i*40%high)))
				w.RunFrames(1)
				drawn += len(draw.FrontFor(w, win).Vertices)
			}
			b.ReportMetric(float64(drawn)/float64(b.N), "vertices/frame")
		})
	}
}
