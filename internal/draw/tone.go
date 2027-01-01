package draw

import (
	"math"

	"github.com/lantervale/ember/color"
)

// Chrome's text on macOS has one of four weights by how light its colour is: each step up moves its glyphs' edges
// out by as much again. How much of a raster's pixel that is depends on how many of those a pixel of the window
// has, one or two; both are fitted to Chrome 158 (ember#2192).
const (
	toneOfOnePixel  = 0.033
	toneOfTwoPixels = 0.09
)

// heavierKey is a font for light text: its size, and how far its glyphs' edges are moved out for it.
type heavierKey struct{ px, tone float32 }

// heavierSize is Size with the glyphs' edges moved out by tone pixels of the raster more.
func (f *Face) heavierSize(px, tone float32) *Font {
	key := heavierKey{quantized(px), tone}
	if fnt, ok := f.heavier[key]; ok {
		return fnt
	}

	fnt, err := newFont(f, key.px, darkened, 0, tone)
	if err != nil {
		panic(err)
	}
	if f.heavier == nil {
		f.heavier = map[heavierKey]*Font{}
	}
	f.heavier[key] = fnt

	return fnt
}

// toneWeight is how far the edges of text in c are moved out for its tone, in pixels of a raster drawn in a window
// of density pixels a point.
func toneWeight(c color.Color, density float32) float32 {
	perPixel := min(max(oversample/density, 1), 2)
	step := toneOfOnePixel + (perPixel-1)*(toneOfTwoPixels-toneOfOnePixel)

	return float32(tone(c)) * step
}

// tone is how light c is, from 0 to 3, as Skia tells the texts it weighs apart: by the two high bits of its luma.
func tone(c color.Color) int {
	s := c.SRGB()
	luma := 0.2126*s[0] + 0.7152*s[1] + 0.0722*s[2]
	level := int(math.Round(float64(luma) * 255))

	return min(max(level, 0), 255) >> 6
}
