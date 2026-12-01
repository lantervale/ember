package css

import (
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/style"
)

var _ = writes(propFontVariations, fontVariationsText, always)

// fontVariationsMoving moves each axis's value as a number when both ends
// set the same axes; other ends flip. Adding sums the axes of ends that
// set the same ones; otherwise the added end replaces the one beneath.
//
//nolint:gochecknoglobals // an interpolation, fixed
var fontVariationsMoving = interp[[]style.FontVariation]{
	lerp: func(a, b []style.FontVariation, t float32) ([]style.FontVariation, bool) {
		return axesWise(a, b, func(x, y float32) float32 { return lerpf(x, y, t) })
	},
	equal: slices.Equal[[]style.FontVariation],
	add: func(under, over []style.FontVariation, _ bool) ([]style.FontVariation, bool) {
		sum, ok := axesWise(under, over, func(x, y float32) float32 { return x + y })
		if !ok {
			return over, true
		}

		return sum, true
	},
}

// axesWise combines the values of a and b axis by axis, when both set
// the same axes, sorted by tag as they compute.
func axesWise(a, b []style.FontVariation, combine func(x, y float32) float32) ([]style.FontVariation, bool) {
	if len(a) == 0 || len(a) != len(b) {
		return nil, false
	}
	out := make([]style.FontVariation, len(a))
	for i := range a {
		if a[i].Tag != b[i].Tag {
			return nil, false
		}
		value := style.Finite(float64(combine(a[i].Value, b[i].Value)), math.MaxFloat32)
		out[i] = style.FontVariation{Tag: a[i].Tag, Value: value}
	}

	return out, true
}

// fontVariationsText is font-variation-settings as getComputedStyle
// writes it.
func fontVariationsText(s *style.Computed) string {
	axes := s.Font.Variations
	if len(axes) == 0 {
		return kwNormal
	}
	parts := make([]string, len(axes))
	for i, axis := range axes {
		parts[i] = cssString(axis.Tag) + " " + decimal(axis.Value)
	}

	return strings.Join(parts, ", ")
}
