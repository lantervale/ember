package ui_test

import (
	"testing"
	"time"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// BenchmarkAPageWithEmojiIsPainted paints a page of Japanese, with emoji and without, for the first time and
// again scrolled: what the first costs more is reading the pictures.
func BenchmarkAPageWithEmojiIsPainted(b *testing.B) {
	const prose = "吾輩は猫である。名前はまだ無い。どこで生れたかとんと見当がつかぬ。"
	for name, end := range map[string]string{"emoji": "1\ufe0f\u20e3 ❤\ufe0f 👋🏽", "without": ""} {
		b.Run(name, func(b *testing.B) {
			var first, again time.Duration
			batches := 0
			for range b.N {
				doc := usual.Document(ui.SystemFonts(), ui.ScrollingViewport(), css.CSS(`
					p {
						font: 16px Helvetica, "Apple Color Emoji";
					}
				`))
				for i := range 300 {
					text := prose
					if i%5 == 0 {
						text += end
					}
					doc.Body().Append(html.P(ui.Text(text)))
				}
				fonts.Of(doc).Await()
				win := platform.NewWindow(platform.Size(1000, 700))
				win.Add(doc)
				w := ember.New().AddEntities(win)
				most := time.Duration(0)
				for range 4 {
					w.RunFrames(1)
					most = max(most, doc.Costs().Paint)
				}
				first += most
				batches += len(draw.FrontFor(w, win).Batches)

				ui.ScrollTo(doc, doc.HTML(), geom.V2(0, 300))
				w.RunFrames(1)
				again += doc.Costs().Paint
			}
			b.ReportMetric(float64(first.Microseconds())/float64(b.N), "first-µs")
			b.ReportMetric(float64(again.Microseconds())/float64(b.N), "scrolled-µs")
			b.ReportMetric(float64(batches)/float64(b.N), "batches")
		})
	}
}
