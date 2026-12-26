package css

import (
	"fmt"

	"github.com/lantervale/ember/internal/computed"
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

	out[computed.PropContainIntrinsicWidth] = width
	out[computed.PropContainIntrinsicHeight] = height
	return nil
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

var _ = writes(computed.PropContainIntrinsicWidth, func(s *computed.Computed) string {
	return intrinsicSizeText(s.ContainIntrinsic.Width)
}, always)

var _ = writes(computed.PropContainIntrinsicHeight, func(s *computed.Computed) string {
	return intrinsicSizeText(s.ContainIntrinsic.Height)
}, always)

var _ = writesShorthand(computed.ShortContainIntrinsic, pairText)
