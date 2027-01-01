package draw

import (
	"math"

	"github.com/lantervale/ember/color"
)

// Weighing is how heavy a face's text is by the lightness of its colour.
type Weighing uint8

const (
	// OneWeight is the engine's own: stems darkened alike in every colour.
	OneWeight Weighing = iota
	// ChromesOnMacOS has light text heavier in four steps, over that darkening.
	ChromesOnMacOS
	// ChromesOnWindows has it heavier in eight, over the glyphs' exact coverage: dark text is not darkened there,
	// and font smoothing says nothing.
	ChromesOnWindows
)

// steps are how far each step of lightness moves the glyphs' edges out, in pixels of the raster: how much that is
// depends on how many of those a pixel of the window has. All are fitted to Chrome 158 (ember#2192).
type steps struct{ ofOnePixel, ofTwoPixels float32 }

//nolint:gochecknoglobals // what was measured
var (
	macOSSteps   = steps{ofOnePixel: 0.033, ofTwoPixels: 0.09}
	windowsSteps = steps{ofOnePixel: 0.025, ofTwoPixels: 0.045}
)

// firstHeavierOnWindows is the last of Chrome's eight steps on Windows that is no heavier than black.
const firstHeavierOnWindows = 2

// at is a step in a window of density pixels a point.
func (s steps) at(density float32) float32 {
	perPixel := min(max(oversample/density, 1), 2)

	return s.ofOnePixel + (perPixel-1)*(s.ofTwoPixels-s.ofOnePixel)
}

// weigh is how text in c is rasterized in a window of density pixels a point, and how far its edges are moved out
// for its tone.
func (w Weighing) weigh(c color.Color, density float32) (smoothing, float32) {
	switch w {
	case ChromesOnMacOS:
		return darkened, float32(tone(c)>>6) * macOSSteps.at(density)
	case ChromesOnWindows:
		return exact, float32(max(tone(c)>>5-firstHeavierOnWindows, 0)) * windowsSteps.at(density)
	case OneWeight:
	}

	return darkened, 0
}

// tone is how light c is, its luma from 0 to 255: Skia tells the texts it weighs apart by the high bits of it.
func tone(c color.Color) int {
	s := c.SRGB()
	luma := 0.2126*s[0] + 0.7152*s[1] + 0.0722*s[2]
	level := int(math.Round(float64(luma) * 255))

	return min(max(level, 0), 255)
}

// tonedKey is a font for text of a tone: its size, how it is rasterized, and how far its glyphs' edges are moved
// out for the tone.
type tonedKey struct {
	px   float32
	how  smoothing
	tone float32
}

// weighed is the font of text in c at px in a window of density pixels a point.
func (f *Face) weighed(px float32, c color.Color, density float32) *Font {
	how, more := f.weighing.weigh(c, density)
	switch {
	case more > 0:
		return f.tonedSize(px, how, more)
	case how == exact:
		return f.ExactSize(px)
	default:
		return f.Size(px)
	}
}

// tonedSize is the font at px rasterized as how says, its glyphs' edges moved out by tone pixels of the raster more.
func (f *Face) tonedSize(px float32, how smoothing, tone float32) *Font {
	key := tonedKey{quantized(px), how, tone}
	if fnt, ok := f.toned[key]; ok {
		return fnt
	}

	fnt, err := newFont(f, key.px, how, 0, tone)
	if err != nil {
		panic(err)
	}
	if f.toned == nil {
		f.toned = map[tonedKey]*Font{}
	}
	f.toned[key] = fnt

	return fnt
}
