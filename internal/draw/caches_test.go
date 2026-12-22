package draw //nolint:testpackage // white-box: reaches a font's counters

import (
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
	assert.Equal(t, len(fnt.Atlas.Pix)+len(exact.Atlas.Pix), stats.Bytes)
	assert.Equal(t, filled+2, fnt.hits, "é twice, rasterized with the first fill")
	assert.Equal(t, fnt.hits+exact.hits, stats.Hits, "the fonts' counts summed")
	assert.Equal(t, fnt.misses+exact.misses, stats.Misses)
	assert.Positive(t, stats.Misses, "the first fills")

	face.Empty()
	again := face.Size(16)

	assert.Equal(t, caches.Stats{Name: "glyph atlas", Owner: "tested", Entries: 1, Bytes: len(again.Atlas.Pix),
		Misses: again.misses, Hits: again.hits}, face.Stats(), "a new font, counted afresh")
	assert.NotSame(t, fnt, again)
	assert.Equal(t, before, bits(again, 'é'), "the same pixels")
	assert.NotEmpty(t, before)
}
