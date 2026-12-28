package css

import (
	"fmt"

	"github.com/lantervale/ember/internal/computed"
)

// ratioParts are the ratio of an aspect-ratio and whether auto is in it:
// auto, a ratio, or both in either order, a ratio being a number or two
// numbers on either side of a slash, none of them negative, a math function
// of numbers held at 0.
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

	if len(v) == 0 && r.Auto {
		return computed.Ratio{}, nil
	}
	width, height, ok := ratioSides(v)
	if !ok {
		return computed.Ratio{}, bad
	}
	r.W, r.H = float32(width), float32(height)

	return r, nil
}

// ratioSides are the two numbers of a ratio, the second 1 where it is not written.
func ratioSides(v []Component) (float64, float64, bool) {
	switch {
	case len(v) == 1:
		width, ok := knownNumber(v[0])

		return width, 1, ok
	case len(v) == 3 && isSlash(v[1]):
		width, okWidth := knownNumber(v[0])
		height, okHeight := knownNumber(v[2])

		return width, height, okWidth && okHeight
	}

	return 0, 0, false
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
