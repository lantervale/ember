package css

import (
	"github.com/lantervale/ember/internal/blend"
)

const (
	fnColorLayers = "color-layers"
	kwScreen      = "screen"
	// modeColor is the blend mode named color, not the function.
	modeColor = "color"
)

// layerModes are color-layers()'s blend modes by name.
//
//nolint:gochecknoglobals // a fixed table
var layerModes = map[string]blend.Mode{
	kwNormal: blend.Normal, "multiply": blend.Multiply, kwScreen: blend.Screen, "overlay": blend.Overlay,
	"darken": blend.Darken, "lighten": blend.Lighten, "color-dodge": blend.ColorDodge,
	"color-burn": blend.ColorBurn, "hard-light": blend.HardLight, "soft-light": blend.SoftLight,
	"difference": blend.Difference, "exclusion": blend.Exclusion, "hue": blend.Hue,
	"saturation": blend.Saturation, modeColor: blend.Color, "luminosity": blend.Luminosity,
}

// premultiplied is c with its channels times its alpha.
func premultiplied(c Color) [4]float32 {
	a := float32(c.A)
	return [4]float32{float32(c.R) * a, float32(c.G) * a, float32(c.B) * a, a}
}

// straight is a premultiplied colour as an sRGB colour of its own.
func straight(px [4]float32) colour {
	a := float64(px[3])
	col := colour{sp: spaceSRGB, alpha: min(max(a, 0), 1)}
	if a <= 0 {
		return col
	}
	for i := range 3 {
		col.ch[i] = min(max(float64(px[i])/a, 0), 1)
	}
	return col
}

// withoutNormalMode is color-layers()'s arguments with a leading normal
// and its comma left out, as the CSSOM writes them.
func withoutNormalMode(args []Component) []Component {
	toks := items(args)
	if len(toks) < 2 || !isWord(toks[0], kwNormal) || toks[1].Kind != Comma {
		return args
	}
	return toks[2:]
}
