package draw //nolint:testpackage // white-box: reaches the fonts of a face

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/color"
)

// TestTextIsOfOneOfChromesTones has the tones as Chrome 158 weighed them, four on macOS and eight on Windows.
func TestTextIsOfOneOfChromesTones(t *testing.T) {
	for hex, want := range map[string]struct{ macOS, windows int }{
		"#000000": {0, 0},
		"#202020": {0, 1},
		"#0000ff": {0, 0},
		"#404040": {1, 2},
		"#606060": {1, 3},
		"#808080": {2, 4},
		"#a0a0a0": {2, 5},
		"#00ff00": {2, 5},
		"#c0c0c0": {3, 6},
		"#9ecbff": {3, 6},
		"#ffcc00": {3, 6},
		"#e0e0e0": {3, 7},
		"#ffffff": {3, 7},
	} {
		how, more := ChromesOnMacOS.weigh(color.Hex(hex), 2)
		assert.Equal(t, darkened, how)
		assert.InDelta(t, float32(want.macOS)*macOSSteps.ofOnePixel, more, 1e-6, "%s on macOS", hex)

		how, more = ChromesOnWindows.weigh(color.Hex(hex), 2)
		assert.Equal(t, exact, how)
		assert.InDelta(t, float32(max(want.windows-2, 0))*windowsSteps.ofOnePixel, more, 1e-6, "%s on Windows", hex)
	}
}

func letters(t *testing.T) *Face {
	t.Helper()
	face, err := ParseFace("letters", goregular.TTF)
	require.NoError(t, err)

	return face
}

func in(face *Face, c color.Color) *Font {
	return Style{Face: face, Size: 14, Color: c, Density: 2}.Font()
}

func TestLightTextIsHeavierInAFaceWeighedAsChromes(t *testing.T) {
	game := letters(t)
	assert.Same(t, in(game, color.Black), in(game, color.White), "a face of a game has one weight")

	for name, c := range map[string]struct {
		weighing Weighing
		dark     *Font
	}{
		"macOS":   {ChromesOnMacOS, game.Size(14)},
		"Windows": {ChromesOnWindows, game.ExactSize(14)},
	} {
		t.Run(name, func(t *testing.T) {
			web := letters(t).WeighedAs(c.weighing)
			dark, light := in(web, color.Black), in(web, color.White)
			assert.Equal(t, c.dark.Atlas.Pix, dark.Atlas.Pix)

			d, l := dark.glyphAt('l', 0), light.glyphAt('l', 0)
			assert.Greater(t, ink(light.Atlas, l.rect), ink(dark.Atlas, d.rect))
			assert.InDelta(t, d.advance, l.advance, 0, "the room of a letter is the same")
			assert.Same(t, light, in(web, color.White), "kept as the others")
		})
	}
}

func TestFontSmoothingSaysNothingOnWindows(t *testing.T) {
	smoothed := func(how Weighing) (*Font, *Font) {
		face := letters(t).WeighedAs(how)
		antialiased := Style{Face: face, Size: 14, Color: color.White, Density: 2, Exact: true}

		return in(face, color.White), antialiased.Font()
	}

	auto, antialiased := smoothed(ChromesOnWindows)
	assert.Same(t, auto, antialiased)

	auto, antialiased = smoothed(ChromesOnMacOS)
	assert.NotSame(t, auto, antialiased)
}

func TestAScreenOfOnePixelAPointHasHeavierLightText(t *testing.T) {
	for _, s := range []steps{macOSSteps, windowsSteps} {
		assert.InDelta(t, s.ofTwoPixels, s.at(1), 1e-6)
		assert.InDelta(t, s.ofOnePixel, s.at(2), 1e-6)
		assert.InDelta(t, s.ofOnePixel, s.at(3), 1e-6)
		assert.Greater(t, s.at(1), s.at(1.5))
		assert.Greater(t, s.at(1.5), s.at(2))
	}
}

func TestAFaceEmptiedLetsItsFontsOfAToneGo(t *testing.T) {
	face := letters(t).WeighedAs(ChromesOnMacOS)
	font := in(face, color.White)
	assert.Equal(t, 1, face.Stats().Entries)

	face.Empty()

	assert.Zero(t, face.Stats().Entries)
	assert.NotSame(t, font, in(face, color.White))
}
