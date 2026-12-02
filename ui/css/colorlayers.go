package css

import (
	"fmt"
	"strings"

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

// layers reads color-layers(): a blend mode or none, normal, then one
// colour or more, the first on top, as background layers are; each is
// blended onto the ones under it, in sRGB.
func (p colourParser) layers(args []Component) (colour, error) {
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	mode := blend.Normal
	first := items(parts[0])
	if len(first) == 1 && first[0].Kind == Ident {
		if m, ok := layerModes[strings.ToLower(first[0].Text)]; ok {
			mode = m
			parts = parts[1:]
		}
	}
	if len(parts) == 0 {
		return colour{}, fmt.Errorf("color-layers() takes one colour or more")
	}

	var under [4]float32
	for i := len(parts) - 1; i >= 0; i-- {
		toks := items(parts[i])
		if len(toks) != 1 {
			return colour{}, fmt.Errorf("color-layers() takes colours, found %q", join(parts[i]))
		}
		layer, err := p.read(toks[0], true)
		if err != nil {
			return colour{}, fmt.Errorf("color-layers(): %w", err)
		}
		over := premultiplied(layer.sRGB())
		under = blend.Pixel(over, under, mode)
	}

	return straight(under), nil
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
