package css

import (
	"fmt"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	propContainIntrinsicWidth  = "contain-intrinsic-width"
	propContainIntrinsicHeight = "contain-intrinsic-height"
	shortContainIntrinsic      = "contain-intrinsic-size"
)

//nolint:gochecknoglobals // a grammar term, built once
var intrinsicLength = dimTerm(nonNegative)

// intrinsicSizeEnd is how many of v's first components make one axis of
// contain-intrinsic-size: none or a length, auto before either.
func intrinsicSizeEnd(v []Component) (int, error) {
	at := 0
	if at < len(v) && isWord(v[at], kwAuto) {
		at++
	}
	if at >= len(v) {
		return 0, fmt.Errorf("contain-intrinsic-size takes none or a length after auto, found %q", join(v))
	}

	value := v[at]
	if isWord(value, kwNone) {
		return at + 1, nil
	}
	if err := intrinsicLength(value); err != nil {
		return 0, err
	}
	return at + 1, nil
}

// checkIntrinsicSize takes one axis of contain-intrinsic-size.
func checkIntrinsicSize(v []Component) error {
	end, err := intrinsicSizeEnd(v)
	if err != nil {
		return err
	}
	if end != len(v) {
		return fmt.Errorf("contain-intrinsic-size takes one value an axis, found %q", join(v))
	}
	return nil
}

// expandContainIntrinsic gives the width the first axis's value, and the
// height the second's, or the first's when there is no second.
func expandContainIntrinsic(v []Component, out map[string][]Component) error {
	widthEnd, err := intrinsicSizeEnd(v)
	if err != nil {
		return err
	}
	width := v[:widthEnd]
	height := v[widthEnd:]
	if len(height) == 0 {
		height = width
	}
	err = checkIntrinsicSize(height)
	if err != nil {
		return err
	}

	out[propContainIntrinsicWidth] = width
	out[propContainIntrinsicHeight] = height
	return nil
}

// intrinsicSize is the computed value of one axis of
// contain-intrinsic-size.
func (x *ctx) intrinsicSize(v []Component) computed.IntrinsicSize {
	var s computed.IntrinsicSize
	if isWord(v[0], kwAuto) {
		s.Auto = true
		v = v[1:]
	}
	if isWord(v[0], kwNone) {
		return s
	}

	s.Fixed = true
	s.Px = x.length(v[0]).Px
	return s
}

// intrinsicSizes interpolates two lengths both auto or both not; any
// other pair flips halfway.
//
//nolint:gochecknoglobals // an interpolation, fixed
var intrinsicSizes = interp[computed.IntrinsicSize]{
	lerp: func(a, b computed.IntrinsicSize, t float32) (computed.IntrinsicSize, bool) {
		if !a.Fixed || !b.Fixed || a.Auto != b.Auto {
			return a, false
		}
		mixed := a
		mixed.Px = max(lerpf(a.Px, b.Px, t), 0)
		return mixed, true
	},
	equal: same[computed.IntrinsicSize],
	add: func(a, b computed.IntrinsicSize, _ bool) (computed.IntrinsicSize, bool) {
		if !a.Fixed || !b.Fixed || a.Auto != b.Auto {
			return a, false
		}
		sum := a
		sum.Px += b.Px
		return sum, true
	},
}

func containIntrinsicProps() map[string]prop {
	width := func(c *computed.Computed) *computed.IntrinsicSize { return &c.ContainIntrinsic.Width }
	height := func(c *computed.Computed) *computed.IntrinsicSize { return &c.ContainIntrinsic.Height }

	return map[string]prop{
		propContainIntrinsicWidth:  field(width, (*ctx).intrinsicSize, intrinsicSizes),
		propContainIntrinsicHeight: field(height, (*ctx).intrinsicSize, intrinsicSizes),
	}
}

// intrinsicSizeText is one axis of contain-intrinsic-size as
// getComputedStyle writes it.
func intrinsicSizeText(s computed.IntrinsicSize) string {
	value := kwNone
	if s.Fixed {
		value = pixels(float64(s.Px))
	}
	if s.Auto {
		return kwAuto + " " + value
	}
	return value
}

var _ = writes(propContainIntrinsicWidth, func(s *computed.Computed) string {
	return intrinsicSizeText(s.ContainIntrinsic.Width)
}, always)

var _ = writes(propContainIntrinsicHeight, func(s *computed.Computed) string {
	return intrinsicSizeText(s.ContainIntrinsic.Height)
}, always)

var _ = writesShorthand(shortContainIntrinsic, pairText)
