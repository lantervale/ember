package gpu //nolint:testpackage // benchmarks the unexported stamp of a pass

import (
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/render"
)

// pagePass is a pass as a page's stacking context draws one: many batches of
// rectangles and text, a picture or an image now and then.
func pagePass(batches int) *draw.Pass {
	p := draw.NewPass()
	p.Width, p.Height, p.Screen = 1280, 800, geom.V2(1280, 800)
	p.List.Reset(0)
	images := []*render.Texture{{}, {}, {}, {}}
	for i := range batches {
		at := geom.Rect{X: float32(i % 40 * 32), Y: float32(i / 40 * 20), W: 30, H: 18}
		if i%8 == 7 {
			p.List.Image(at, images[i%len(images)], geom.Rect{W: 1, H: 1}, color.White)

			continue
		}
		p.List.Rect(at, color.White)
		p.List.Rect(geom.Rect{X: at.X, Y: at.Y + 2, W: 26, H: 12}, color.Black)
	}

	return p
}

func BenchmarkStampOfAPagePass(b *testing.B) {
	r := stamper()
	p := pagePass(400)
	var s passStamp
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		r.stampOf(p, &s)
	}
}
