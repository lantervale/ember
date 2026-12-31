package draw //nolint:testpackage // white-box: reaches draw's unexported state

import (
	"testing"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/geom"
)

// BenchmarkTextOfLettersDrawn draws lines of plain letters, whose glyphs are kept.
func BenchmarkTextOfLettersDrawn(b *testing.B) {
	const line = "the article tells of the years that followed, their battles and their cost"
	face := mustFace("measured", goregular.TTF)
	var c List
	c.Reset(0)
	b.ReportAllocs()
	for b.Loop() {
		c.Reset(0)
		for y := range 20 {
			c.Text(geom.V2(0, float32(20*y)), line, Style{Face: face, Size: 16})
		}
	}
}
