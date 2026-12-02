package svg

import (
	"image"

	compositing "github.com/lantervale/ember/internal/blend"
)

// blendOnto draws layer over dst through opacity, its colours mixed with
// those under them by mode.
func blendOnto(dst, layer *image.RGBA, opacity float64, mode BlendMode) {
	o := float32(opacity) / 255
	b := layer.Rect
	for y := b.Min.Y; y < b.Max.Y; y++ {
		src := layer.Pix[layer.PixOffset(b.Min.X, y):][:4*b.Dx()]
		out := dst.Pix[dst.PixOffset(b.Min.X, y):][:4*b.Dx()]
		for i := 0; i < len(src); i += 4 {
			if src[i+3] == 0 {
				continue
			}
			s := [4]float32{float32(src[i]) * o, float32(src[i+1]) * o, float32(src[i+2]) * o, float32(src[i+3]) * o}
			d := [4]float32{float32(out[i]) / 255, float32(out[i+1]) / 255, float32(out[i+2]) / 255, float32(out[i+3]) / 255}
			px := blendPixel(s, d, mode)
			a := min(max(px[3], 0), 1)
			out[i+3] = uint8(a*255 + 0.5)
			for c := range 3 {
				out[i+c] = uint8(min(max(px[c], 0), a)*255 + 0.5)
			}
		}
	}
}

// blendPixel is the premultiplied colour s drawn over b by mode, as CSS
// compositing mixes them (package internal/blend).
func blendPixel(s, b [4]float32, mode BlendMode) [4]float32 {
	return compositing.Pixel(s, b, blendModeOf[mode])
}

// blendModeOf are svg's blend modes as package blend names them.
//
//nolint:gochecknoglobals // a fixed table
var blendModeOf = [...]compositing.Mode{
	BlendNormal:      compositing.Normal,
	BlendMultiply:    compositing.Multiply,
	BlendScreen:      compositing.Screen,
	BlendOverlay:     compositing.Overlay,
	BlendDarken:      compositing.Darken,
	BlendLighten:     compositing.Lighten,
	BlendColorDodge:  compositing.ColorDodge,
	BlendColorBurn:   compositing.ColorBurn,
	BlendHardLight:   compositing.HardLight,
	BlendSoftLight:   compositing.SoftLight,
	BlendDifference:  compositing.Difference,
	BlendExclusion:   compositing.Exclusion,
	BlendHue:         compositing.Hue,
	BlendSaturation:  compositing.Saturation,
	BlendColor:       compositing.Color,
	BlendLuminosity:  compositing.Luminosity,
	BlendPlusLighter: compositing.PlusLighter,
}
