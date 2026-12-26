package css

import (
	"fmt"

	"github.com/lantervale/ember/internal/computed"
)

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

// ratioOf is the ratio v says.
func ratioOf(v []Component) computed.Ratio {
	r, _ := ratioParts(v)

	return r
}

// aspectRatioText is aspect-ratio as getComputedStyle writes it.
func aspectRatioText(s *computed.Computed) string {
	return ratioDeclared(s.AspectRatio)
}

// ratioDeclared is a ratio as a declaration says it.
func ratioDeclared(r computed.Ratio) string {
	if r.W == 0 && r.H == 0 {
		return kwAuto
	}
	ratio := decimal(r.W) + " / " + decimal(r.H)
	if r.Auto {
		return kwAuto + " " + ratio
	}
	return ratio
}

var _ = writes(computed.PropAspectRatio, aspectRatioText, always)
