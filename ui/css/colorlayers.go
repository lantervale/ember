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

// withoutNormalMode is color-layers()'s arguments with a leading normal
// and its comma left out, as the CSSOM writes them.
func withoutNormalMode(args []Component) []Component {
	toks := items(args)
	if len(toks) < 2 || !isWord(toks[0], kwNormal) || toks[1].Kind != Comma {
		return args
	}
	return toks[2:]
}
