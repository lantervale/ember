package draw //nolint:testpackage // white-box: reaches a font's counters

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/caches"
)

// bits are the pixels of r's glyph in fnt's atlas.
func bits(fnt *Font, r rune) []byte {
	g := fnt.glyph(r)
	var out []byte
	for y := g.rect.Min.Y; y < g.rect.Max.Y; y++ {
		for x := g.rect.Min.X; x < g.rect.Max.X; x++ {
			out = append(out, fnt.Atlas.AlphaAt(x, y).A)
		}
	}

	return out
}

func TestAFaceIsACacheOfItsFontsThatEmptiesToTheSameGlyphs(t *testing.T) {
	face := mustFace("tested", goregular.TTF)
	fnt := face.Size(16)
	filled := fnt.hits
	before := bits(fnt, 'é')
	bits(fnt, 'é')
	exact := face.ExactSize(12)
	stats := face.Stats()

	assert.Equal(t, "glyph atlas", stats.Name)
	assert.Equal(t, "tested", stats.Owner)
	assert.Equal(t, 2, stats.Entries, "one font a size")
	assert.Equal(t, fnt.held()+exact.held(), stats.Bytes)
	assert.Equal(t, filled+2, fnt.hits, "é twice, rasterized with the first fill")
	assert.Equal(t, fnt.hits+exact.hits, stats.Hits, "the fonts' counts summed")
	assert.Equal(t, fnt.misses+exact.misses, stats.Misses)
	assert.Positive(t, stats.Misses, "the first fills")

	face.Empty()
	again := face.Size(16)

	assert.Equal(t, caches.Stats{Name: "glyph atlas", Owner: "tested", Entries: 1, Bytes: again.held(),
		Misses: again.misses, Hits: again.hits}, face.Stats(), "a new font, counted afresh")
	assert.NotSame(t, fnt, again)
	assert.Equal(t, before, bits(again, 'é'), "the same pixels")
	assert.NotEmpty(t, before)
}

// TestAFontIsCountedWithWhatGoesWithItsAtlas has the heap grow by about as much as each font says.
func TestAFontIsCountedWithWhatGoesWithItsAtlas(t *testing.T) {
	const sizes = 30
	face := mustFace("tested", goregular.TTF)

	before := liveHeap()
	for i := range sizes {
		face.ExactSize(float32(10+i)).measure("some text of its own", "", 0, 1, round{})
	}
	grown := liveHeap() - before

	assert.InEpsilon(t, grown, face.Stats().Bytes, 0.1)
	assert.Greater(t, face.Size(12).held(), len(face.Size(12).Atlas.Pix)+30_000, "the table of the ASCII glyphs")
	runtime.KeepAlive(face)
}

// liveHeap is the bytes of the heap that are reached.
func liveHeap() int {
	runtime.GC()
	runtime.GC()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return int(m.HeapAlloc)
}
