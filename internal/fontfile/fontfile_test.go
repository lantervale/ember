package fontfile_test

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"github.com/lantervale/ember/internal/fontfile"
	"github.com/lantervale/ember/internal/fontfile/fontfiletest"
)

func TestAFontOfALargeCmapIsReadWhole(t *testing.T) {
	const count = 40000
	ttf := fontfiletest.LargeCmap(count)
	_, err := sfnt.Parse(ttf)
	require.Error(t, err, "sfnt takes it now: this package is not needed any more")

	font, err := fontfile.Parse(ttf)
	require.NoError(t, err)

	var buf sfnt.Buffer
	glyph := func(r rune) sfnt.GlyphIndex {
		found, refused := font.GlyphIndex(&buf, r)
		require.NoError(t, refused)

		return found
	}
	for _, i := range []int{0, 1, 199, 200, 19999, 20000, count - 1} {
		assert.Equal(t, sfnt.GlyphIndex(1+i%200), glyph(rune('A'+2*i)), "group %d", i)
		assert.Zero(t, glyph(rune('A'+2*i+1)), "between groups %d and the next", i)
	}
	assert.Zero(t, glyph('@'), "before the first")
	assert.Zero(t, glyph(-1))

	plain, err := fontfile.Parse(goregular.TTF)
	require.NoError(t, err)
	outline, err := font.LoadGlyph(&buf, 36, fixed.I(20), nil)
	require.NoError(t, err)
	var other sfnt.Buffer
	want, err := plain.LoadGlyph(&other, 36, fixed.I(20), nil)
	require.NoError(t, err)
	assert.Equal(t, want, outline, "its outlines are the file's")
}

func TestAnyOtherFontIsSfnts(t *testing.T) {
	font, err := fontfile.Parse(goregular.TTF)
	require.NoError(t, err)
	parsed, err := sfnt.Parse(goregular.TTF)
	require.NoError(t, err)

	var buf sfnt.Buffer
	for r := range rune(0x2200) {
		want, _ := parsed.GlyphIndex(&buf, r)
		got, _ := font.GlyphIndex(&buf, r)
		assert.Equal(t, want, got, "%U", r)
	}

	atTheLimit, err := fontfile.Parse(fontfiletest.LargeCmap(20000))
	require.NoError(t, err)
	last, err := atTheLimit.GlyphIndex(&buf, rune('A'+2*19999))
	require.NoError(t, err)
	assert.Equal(t, sfnt.GlyphIndex(200), last)
}

func TestABrokenFontIsRefused(t *testing.T) {
	whole := fontfiletest.LargeCmap(40000)

	for name, ttf := range map[string][]byte{
		"nothing":             nil,
		"no font":             []byte("these are not the bytes of a font"),
		"a cmap cut short":    whole[:len(whole)-13],
		"a directory alone":   whole[:200],
		"cut in its outlines": whole[:4000],
	} {
		_, err := fontfile.Parse(ttf)
		assert.Error(t, err, name)
	}
}

// encoded is Go Regular whose cmap subtables are of these platforms and encodings, in the
// place of Unicode 2.0, the Mac's and Windows'.
func encoded(subtables ...[2]uint16) []byte {
	ttf := slices.Clone(goregular.TTF)
	record := bytes.Index(ttf, []byte("cmap"))
	cmap := ttf[binary.BigEndian.Uint32(ttf[record+8:]):]
	for i, subtable := range subtables {
		binary.BigEndian.PutUint16(cmap[4+8*i:], subtable[0])
		binary.BigEndian.PutUint16(cmap[6+8*i:], subtable[1])
	}

	return ttf
}

func TestACharacterIsFoundByUnicodeBeforeTheMacsOwnCharacters(t *testing.T) {
	const unicode, mac, unknown = 0, 1, 99
	plain, err := sfnt.Parse(goregular.TTF)
	require.NoError(t, err)

	for _, encoding := range []uint16{0, 1, 2, 3, 4} {
		ttf := encoded([2]uint16{unicode, encoding}, [2]uint16{mac, 0}, [2]uint16{mac, unknown})
		font, refused := fontfile.Parse(ttf)
		require.NoError(t, refused)

		var buf sfnt.Buffer
		for _, r := range "aéÈŁ" {
			want, _ := plain.GlyphIndex(&buf, r)
			got, missed := font.GlyphIndex(&buf, r)
			require.NoError(t, missed)
			assert.Equal(t, want, got, "%c, Unicode's encoding %d", r, encoding)
		}
	}
}
