package draw //nolint:testpackage // white-box: reaches draw's unexported state

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A font records the rectangles of the atlas its new glyphs fill, for the
// GPU to take only those, until it is told the GPU has them.
func TestAFontRecordsTheRectanglesOfItsNewGlyphsUntilUploaded(t *testing.T) {
	f := Regular.With(nil, nil).Size(16)
	f.Uploaded()
	rects, regrown := f.Changes()
	assert.Empty(t, rects)
	assert.False(t, regrown)

	g := f.glyphAt('\u0416', 0)
	rects, regrown = f.Changes()
	require.Len(t, rects, 1, "one glyph drawn")
	assert.Equal(t, g.rect, rects[0], "its rectangle, border included")
	assert.False(t, regrown)

	whole := f.Atlas.Rect.Dx() * f.Atlas.Rect.Dy()
	part := rects[0].Dx() * rects[0].Dy()
	t.Logf("a new glyph: %d bytes of the atlas's %d", part, whole)
	assert.Less(t, part*50, whole, "a fiftieth of the atlas at most")

	f.Uploaded()
	rects, _ = f.Changes()
	assert.Empty(t, rects, "taken")
}

// An atlas that grew is a new picture, which the GPU takes whole.
func TestAFontWhoseAtlasGrewHasTheGPUTakeItWhole(t *testing.T) {
	f := Regular.With(nil, nil).Size(40)
	f.Uploaded()
	height := f.Atlas.Rect.Dy()
	for r := rune(0x100); f.Atlas.Rect.Dy() == height; r++ {
		require.Less(t, r, rune(0x1000), "the atlas grows before the glyphs run out")
		f.glyphAt(r, 0)
	}
	rects, regrown := f.Changes()
	assert.True(t, regrown)
	assert.NotEmpty(t, rects)

	f.Uploaded()
	rects, regrown = f.Changes()
	assert.Empty(t, rects)
	assert.False(t, regrown, "the new picture is taken")
}
