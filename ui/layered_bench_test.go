package ui_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/ui"
)

// layeredSheet makes each thumbnail and each note of the long page a
// stacking context, as an encyclopedia's faded and raised boxes are: 4,000
// contexts in 1,000 sections, each a chunk kept by reference (decision
// 0286).
const layeredSheet = longSheet + `
.thumb { opacity: 0.99; }
.note { z-index: 1; }
`

// BenchmarkLayeredPageScrollFrame is BenchmarkLongPageScrollFrame on a page
// of stacking contexts: a scroll frame places the page's chunks, and every
// screen a whole paint records them again, in the room they hold.
func BenchmarkLayeredPageScrollFrame(b *testing.B) {
	doc, w, win := longPageStyled(b, 1000, nil, layeredSheet)
	high := ui.ScrollSize(doc, doc.HTML()).Y - 700
	vertices := 0
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		ui.ScrollTo(doc, doc.HTML(), geom.V2(0, float32(i*37%int(high))))
		w.RunFrames(1)
		vertices += len(draw.FrontFor(w, win).Vertices)
	}
	b.ReportMetric(float64(vertices)/float64(b.N), "vertices/frame")
}
