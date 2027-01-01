package draw //nolint:testpackage // white-box: reaches the fonts of a face

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/color"
)

// TestTextIsOfOneOfChromesFourTones has the tones as Chrome 158 weighed them on macOS.
func TestTextIsOfOneOfChromesFourTones(t *testing.T) {
	for hex, want := range map[string]int{
		"#000000": 0, "#202020": 0, "#ff0000": 0, "#0000ff": 0, "#800080": 0,
		"#404040": 1, "#606060": 1,
		"#808080": 2, "#a0a0a0": 2, "#00ff00": 2,
		"#c0c0c0": 3, "#ffffff": 3, "#9ecbff": 3, "#ffcc00": 3,
	} {
		assert.Equal(t, want, tone(color.Hex(hex)), "%s", hex)
	}
}

func TestLightTextIsHeavierInAFaceWeighedByToneAlone(t *testing.T) {
	parsed := func() *Face {
		face, err := ParseFace("letters", goregular.TTF)
		require.NoError(t, err)

		return face
	}
	plain, web := parsed(), parsed().WeighedByTone()
	black := Style{Size: 14, Color: color.Black, Density: 2}
	white := Style{Size: 14, Color: color.White, Density: 2}
	in := func(s Style, face *Face) *Font {
		s.Face = face

		return s.Font()
	}

	assert.Same(t, in(black, plain), in(white, plain), "a face of a game has one weight")
	assert.Equal(t, in(white, plain).Atlas.Pix, in(black, web).Atlas.Pix, "dark text is as it was")

	light, dark := in(white, web), in(black, web)
	l, d := light.glyphAt('l', 0), dark.glyphAt('l', 0)
	assert.Greater(t, ink(light.Atlas, l.rect), ink(dark.Atlas, d.rect))
	assert.InDelta(t, d.advance, l.advance, 0, "the room of a letter is the same")
	assert.Same(t, light, in(white, web), "kept as the others")
	assert.Same(t, web.ExactSize(14), Style{Face: web, Size: 14, Color: color.White, Exact: true}.Font())
}

func TestAScreenOfOnePixelAPointHasHeavierLightText(t *testing.T) {
	assert.InDelta(t, 3*toneOfTwoPixels, toneWeight(color.White, 1), 1e-6)
	assert.InDelta(t, 3*toneOfOnePixel, toneWeight(color.White, 2), 1e-6)
	assert.InDelta(t, 3*toneOfOnePixel, toneWeight(color.White, 3), 1e-6)
	assert.Greater(t, toneWeight(color.White, 1), toneWeight(color.White, 1.5))
	assert.Greater(t, toneWeight(color.White, 1.5), toneWeight(color.White, 2))
	assert.Zero(t, toneWeight(color.Black, 1))
}

func TestAFaceEmptiedLetsItsHeavierFontsGo(t *testing.T) {
	face, err := ParseFace("letters", goregular.TTF)
	require.NoError(t, err)
	face = face.WeighedByTone()
	font := Style{Face: face, Size: 14, Color: color.White, Density: 2}.Font()
	assert.Equal(t, 1, face.Stats().Entries)

	face.Empty()

	assert.Zero(t, face.Stats().Entries)
	assert.NotSame(t, font, Style{Face: face, Size: 14, Color: color.White, Density: 2}.Font())
}
