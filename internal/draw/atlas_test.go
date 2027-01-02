package draw //nolint:testpackage // white-box: reaches draw's unexported state

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/math/fixed"
)

func TestAHugeFontsAtlasStaysWithinWhatADeviceTakes(t *testing.T) {
	f := Regular.Size(400)
	assert.LessOrEqual(t, f.Atlas.Rect.Dx(), MaxAtlasSide)
	assert.LessOrEqual(t, f.Atlas.Rect.Dy(), MaxAtlasSide)

	g := f.glyphAt('G', 0)
	assert.False(t, g.rect.Empty(), "and it still draws its glyphs")
	assert.True(t, g.rect.In(f.Atlas.Rect))
	assert.InDelta(t, Regular.Size(40).glyphAt('G', 0).advance*10, g.advance, 1, "at the font's advances")
}

func TestAFullAtlasDrawsNoNewGlyphAndKeepsItsAdvance(t *testing.T) {
	f := Regular.Size(1500)
	var drawn, left int
	for r := 'A'; r <= 'z'; r++ {
		g := f.glyphAt(r, 0)
		assert.Positive(t, g.advance, "%c", r)
		if g.rect.Empty() {
			left++
		} else {
			drawn++
			assert.True(t, g.rect.In(f.Atlas.Rect), "%c", r)
		}
	}
	assert.LessOrEqual(t, f.Atlas.Rect.Dx(), MaxAtlasSide)
	assert.LessOrEqual(t, f.Atlas.Rect.Dy(), MaxAtlasSide)
	assert.Positive(t, drawn, "the first glyphs have their room")
	assert.Positive(t, left, "the atlas is full before the alphabet ends")
}

func TestAFontOfAnOrdinarySizeKeepsItsAtlasAndItsGlyphsReady(t *testing.T) {
	f := Regular.Size(16)
	assert.Equal(t, nextPow2(16*(f.cell+2)), f.Atlas.Rect.Dx())
	assert.True(t, f.ascii[int('a')*phases].ready, "its ASCII is rasterized when it is made")
}

func TestATallGlyphKeepsItsPlaceOnceItsRowIsFull(t *testing.T) {
	font := mustFace("own", MonoTTF()).Size(16)
	const side = 6
	tall := font.cell + 5

	var placed []image.Rectangle
	for i := range 3 * font.Atlas.Rect.Dx() / side {
		height := side
		if i%20 == 0 {
			height = tall
		}

		at, room := font.place(side, height)
		if !room {
			t.Fatalf("no room for glyph %d", i)
		}
		for _, other := range placed {
			if at.Overlaps(other) {
				t.Fatalf("glyph %d at %v is over the one at %v", i, at, other)
			}
		}
		placed = append(placed, at)
	}
}

// A glyph longer than any atlas is refused before it is drawn, and keeps its advance: of a large font, and
// of one stroked wide.
func TestAGlyphLongerThanAnyAtlasIsNotDrawn(t *testing.T) {
	for _, f := range []*Font{
		Regular.Size(30_000),
		Regular.Size(1e9),
		Regular.Size(1e30),
		Regular.stroked(40, 1e5, exact),
		Regular.stroked(40, 1e30, exact),
	} {
		g := f.glyphAt('W', 0)

		assert.True(t, g.rect.Empty(), "%v", f.size)
		assert.Positive(t, g.advance, "%v", f.size)
		assert.Positive(t, f.refused, "%v", f.size)
	}
}

// Only what the atlas would refuse is refused.
func TestAGlyphThatFitsAnAtlasIsNotPastIt(t *testing.T) {
	f := Regular.Size(5000)
	for _, r := range ".iW" {
		idx, err := f.sources[0].GlyphIndex(&f.buf, r)
		require.NoError(t, err)

		drawn, _, ok := f.synthetic(0, idx, fixed.Point26_6{}, f.looks[0])
		require.True(t, ok)

		assert.Equal(t, max(drawn.Dx(), drawn.Dy()) > MaxAtlasSide, f.pastAtlas(0, idx, f.looks[0]), "%c", r)
	}
}
