package css

import (
	"fmt"
	"math"

	"github.com/lantervale/ember/ui/internal/computed"
)

const propAspectRatio = "aspect-ratio"

// ratioParts are the ratio of an aspect-ratio and whether auto is in it:
// auto, a ratio, or both in either order, a ratio being a number or two
// numbers on either side of a slash, none of them negative.
func ratioParts(v []Component) (computed.Ratio, error) {
	var r computed.Ratio
	bad := fmt.Errorf("aspect-ratio takes auto, a ratio w / h, or both, found %q", join(v))
	if len(v) > 0 && isWord(v[0], kwAuto) {
		r.Auto = true
		v = v[1:]
	} else if len(v) > 0 && isWord(v[len(v)-1], kwAuto) {
		r.Auto = true
		v = v[:len(v)-1]
	}

	switch {
	case len(v) == 0 && r.Auto:
		return computed.Ratio{}, nil
	case len(v) == 1 && v[0].Kind == Number && v[0].Num >= 0:
		r.W, r.H = float32(v[0].Num), 1
	case len(v) == 3 && v[0].Kind == Number && isSlash(v[1]) && v[2].Kind == Number &&
		v[0].Num >= 0 && v[2].Num >= 0:
		r.W, r.H = float32(v[0].Num), float32(v[2].Num)
	default:
		return computed.Ratio{}, bad
	}
	return r, nil
}

func checkAspectRatio(v []Component) error {
	_, err := ratioParts(v)
	return err
}

// degenerate reports a ratio with a side of 0, or auto alone.
func degenerate(r computed.Ratio) bool { return r.W == 0 || r.H == 0 }

// ratios interpolates aspect-ratio by the logarithm of its value, as
// Chrome does: two ratios, both after auto or neither, neither
// degenerate; any other pair flips halfway. Ratios do not add.
//
//nolint:gochecknoglobals // an interpolation, fixed
var ratios = interp[computed.Ratio]{
	lerp: func(a, b computed.Ratio, t float32) (computed.Ratio, bool) {
		if a.Auto != b.Auto || degenerate(a) || degenerate(b) {
			return a, false
		}
		from := math.Log(float64(a.Value()))
		to := math.Log(float64(b.Value()))
		mixed := math.Exp(from + (to-from)*float64(t))
		return computed.Ratio{W: float32(mixed), H: 1, Auto: a.Auto}, true
	},
	equal: same[computed.Ratio],
}

func aspectRatioProp() prop {
	get := func(c *computed.Computed) *computed.Ratio { return &c.AspectRatio }
	set := func(_ *ctx, v []Component) computed.Ratio {
		r, _ := ratioParts(v)
		return r
	}
	return field(get, set, ratios)
}

// aspectRatioText is aspect-ratio as getComputedStyle writes it.
func aspectRatioText(s *computed.Computed) string {
	r := s.AspectRatio
	if r.W == 0 && r.H == 0 {
		return kwAuto
	}
	ratio := decimal(r.W) + " / " + decimal(r.H)
	if r.Auto {
		return kwAuto + " " + ratio
	}
	return ratio
}

var _ = writes(propAspectRatio, aspectRatioText, always)
