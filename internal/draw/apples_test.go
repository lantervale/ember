package draw //nolint:testpackage // white-box: reaches the pictures a text draws

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/colourfont/colourtest"
)

// struck is a font of family with one picture that fills the em of its A.
func struck(t *testing.T, family string) *Face {
	t.Helper()
	filled := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for i := range filled.Pix {
		filled.Pix[i] = 255
	}
	picture := colourtest.Bitmap{PNG: colourtest.PNG(filled)}
	face, err := ParseFace(family, colourtest.Build(colourtest.Options{
		Family:  family,
		Strikes: map[int]map[rune]colourtest.Bitmap{64: {'A': picture}},
	}))
	require.NoError(t, err)

	return face
}

func TestApplesEmojiTakeTheRoomLayoutGaveThem(t *testing.T) {
	pixels := float32(1)
	face := struck(t, "AppleColorEmoji").LaidOutAt(&pixels)
	small := Style{Face: face, Size: 16}
	plain := Style{Face: struck(t, "Struck").LaidOutAt(&pixels), Size: 16}.Measure("AA").X

	assert.InDelta(t, plain*20/16, small.Measure("AA").X, 1e-3)

	pixels = 2
	assert.InDelta(t, plain, small.Measure("AA").X, 1e-3, "the same font on another screen")

	alone := Style{Face: struck(t, "AppleColorEmoji"), Size: 16}
	assert.InDelta(t, plain, alone.Measure("AA").X, 1e-3, "no layout, no more room")
}

func TestThePictureOfApplesEmojiGrowsWithItsRoom(t *testing.T) {
	bounds := func(size, density, zoom float32) geom.Rect {
		pixels := density * zoom
		face := struck(t, "AppleColorEmoji").LaidOutAt(&pixels)
		f := Style{Face: face, Size: size}.Font()
		var glyph colourGlyph
		f.items("A", "", false, round{}, func(it item) {
			glyph = f.colourItem(it, Style{}.Color, 1, pixels)
		})
		require.NotNil(t, glyph.tex)

		return geom.Rect{
			X: glyph.at.X / glyph.over * pixels,
			Y: glyph.at.Y / glyph.over * pixels,
			W: glyph.size.X / glyph.over * pixels,
			H: glyph.size.Y / glyph.over * pixels,
		}
	}

	// the picture has an empty column and an empty row at its end, of its own pixels
	assert.Equal(t, geom.Rect{Y: -16, W: 20.5, H: 20.5}, bounds(16, 1, 1))
	assert.Equal(t, geom.Rect{Y: -28, W: 33, H: 33}, bounds(16, 2, 1))
	assert.Equal(t, geom.Rect{Y: -19, W: 23, H: 23}, bounds(10, 2, 1))
	assert.Equal(t, bounds(10, 2, 1), bounds(10, 1, 2), "a page at twice its size, as a screen of twice the pixels")
}
