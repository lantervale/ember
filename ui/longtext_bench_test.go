package ui_test

import (
	"fmt"
	"strings"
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

// BenchmarkALongTextScrolls is a whole frame of a plain text file, one element of many lines, whose
// viewport scrolled, with the vertices the frame made.
func BenchmarkALongTextScrolls(b *testing.B) {
	for _, lines := range []int{100, 1000, 10_000, 50_000} {
		b.Run(fmt.Sprintf("%d lines", lines), func(b *testing.B) {
			doc := usual.Document(ui.ScrollingViewport(), css.CSS(`html { scrollbar-width: none; }`))
			file := strings.Repeat("a line of a plain text file, some sixty letters long\n", lines)
			doc.Body().Append(html.Pre(css.Style("margin: 0"), ui.Text(file)))

			win := platform.NewWindow(platform.Size(1000, 700))
			win.Add(doc)
			w := ember.New().AddEntities(win)
			w.RunFrames(3)
			high := int(ui.ScrollSize(doc, doc.HTML()).Y) - 700
			vertices := 0

			b.ResetTimer()
			for i := range b.N {
				ui.ScrollTo(doc, doc.HTML(), geom.V2(0, float32(i*37%high)))
				w.RunFrames(1)
				vertices += len(draw.FrontFor(w, win).Vertices)
			}
			b.ReportMetric(float64(vertices)/float64(b.N), "vertices/frame")
		})
	}
}
