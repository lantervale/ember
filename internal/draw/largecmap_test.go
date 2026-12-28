package draw //nolint:testpackage // reads the glyphs a font draws

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/internal/fontfile/fontfiletest"
)

// A font whose cmap sfnt refuses draws each character's glyph as another font draws that glyph.
func TestAFontOfALargeCmapDrawsItsCharacters(t *testing.T) {
	const wantedGlyph = 36 // Go Regular's A

	large, err := ParseFace("large", fontfiletest.LargeCmap(40000))
	require.NoError(t, err)
	plain, err := ParseFace("plain", goregular.TTF)
	require.NoError(t, err)
	font, other := large.Size(24), plain.Size(24)
	character := func(group int) rune { return rune(fontfiletest.First + 2*group) }

	want := other.glyph('A')
	require.EqualValues(t, wantedGlyph, want.idx)
	for _, group := range []int{wantedGlyph - 1, wantedGlyph - 1 + 150*fontfiletest.Glyphs} {
		got := font.glyph(character(group))

		assert.Equal(t, want.idx, got.idx, "group %d", group)
		assert.InDelta(t, want.advance, got.advance, 0)
		assert.Equal(t, want.size, got.size, "it is drawn, and as large")
		assert.Equal(t, want.offset, got.offset)
	}
}
