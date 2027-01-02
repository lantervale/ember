package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// BenchmarkASlideFrame is a frame of a track of twelve cards that slides for the whole run, in
// a box that cuts it, as a carousel's, and on a free page.
func BenchmarkASlideFrame(b *testing.B) {
	for _, overflow := range []string{"hidden", "visible"} {
		b.Run(overflow, func(b *testing.B) {
			doc := usual.Document(css.CSS(`
				body { margin: 0; }
				.box { width: 900px; height: 260px; margin: 40px; overflow: ` + overflow + `; }
				.track { width: 3000px; transition: transform 100000s linear; display: flex; gap: 10px; }
				.track.on { transform: translateX(-2000px); }
				.card { width: 240px; height: 240px; border: 1px solid; border-radius: 8px; }
			`))
			track := html.Div(ui.Class("track"))
			for i := range 12 {
				words := "The words of a card in a carousel, enough of them to take a few lines."
				track.Append(html.Div(ui.Class("card"), html.H3(ui.Text(fmt.Sprintf("Card %d", i))), html.P(ui.Text(words))))
			}
			doc.Body().Append(html.Div(ui.Class("box"), track))
			win := platform.NewWindow(platform.Size(1000, 700))
			win.Add(doc)
			w := ember.New().AddEntities(win)
			w.RunFrames(3)
			track.AddClass("on")
			w.RunFrames(3)

			b.ReportAllocs()
			b.ResetTimer()
			drawn := 0
			for range b.N {
				w.RunFrames(1)
				drawn += len(draw.FrontFor(w, win).Vertices)
			}
			b.ReportMetric(float64(drawn)/float64(b.N), "vertices/frame")
		})
	}
}

// BenchmarkAWideSlideFrame is a frame of a track of sixty cards with a picture, round corners and a shadow
// each, in a box as wide as a large window.
func BenchmarkAWideSlideFrame(b *testing.B) {
	doc := usual.Document(css.CSS(`
		body { margin: 0; }
		.box { width: 2400px; height: 1200px; overflow: hidden; }
		.track { width: 4800px; transition: transform 100000s linear; display: flex; flex-wrap: wrap; gap: 10px; }
		.track.on { transform: translateX(-2000px); }
		.card { width: 220px; height: 220px; border: 1px solid; border-radius: 8px; box-shadow: 0 2px 8px #0004; }
		.picture { height: 90px; background: linear-gradient(red, blue); border-radius: 8px; }
	`))
	track := html.Div(ui.Class("track"))
	for i := range 60 {
		words := "The words of a card in a carousel, enough of them to take a few lines."
		track.Append(html.Div(
			ui.Class("card"),
			html.Div(ui.Class("picture")),
			html.H3(ui.Text(fmt.Sprintf("Card %d", i))),
			html.P(ui.Text(words)),
		))
	}
	doc.Body().Append(html.Div(ui.Class("box"), track))
	win := platform.NewWindow(platform.Size(2400, 1300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	track.AddClass("on")
	w.RunFrames(3)

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		w.RunFrames(1)
	}
}
