package css

import (
	"errors"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// A grid-lanes container (CSS Grid 3) places its items in lanes:
// grid-lanes-direction is the axis they run along and what is reversed,
// grid-lanes-pack whether an item may go back to fill an earlier hole,
// and fit-tolerance how much shorter a lane must be to be chosen over
// the next one. They are read and computed; nothing lays lanes out yet.

const (
	kwTrackReverse = "track-reverse"
	kwFillReverse  = "fill-reverse"
)

// checkLanesDirection takes normal, or row or column then track-reverse
// and fill-reverse, each at most once, in either order.
func checkLanesDirection(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNormal) {
		return nil
	}
	if len(v) == 0 || len(v) > 3 || !isWord(v[0], kwRow, kwColumn) {
		return errors.New("grid-lanes-direction takes normal, or row or column then its reverses")
	}
	track, fill := false, false
	for _, c := range v[1:] {
		switch {
		case isWord(c, kwTrackReverse) && !track:
			track = true
		case isWord(c, kwFillReverse) && !fill:
			fill = true
		default:
			return errors.New("grid-lanes-direction takes track-reverse and fill-reverse once each")
		}
	}
	return nil
}

//nolint:gochecknoglobals // a grammar term, built once
var fitTolerance = either(sizeLP, words(kwNormal, kwInfinite))

func lanesDirectionOf(_ *ctx, v []Component) computed.LanesDirection {
	if isWord(v[0], kwNormal) {
		return computed.LanesDirection{Normal: true}
	}
	d := computed.LanesDirection{Row: isWord(v[0], kwRow)}
	for _, c := range v[1:] {
		d.TrackReverse = d.TrackReverse || isWord(c, kwTrackReverse)
		d.FillReverse = d.FillReverse || isWord(c, kwFillReverse)
	}
	return d
}

func fitToleranceOf(x *ctx, v []Component) computed.FitTolerance {
	switch {
	case isWord(v[0], kwNormal):
		return computed.FitTolerance{Normal: true}
	case isWord(v[0], kwInfinite):
		return computed.FitTolerance{Infinite: true}
	}
	return computed.FitTolerance{Length: x.length(v[0])}
}

// tolerances interpolate as lengths, never below zero; normal and
// infinite flip halfway.
//
//nolint:gochecknoglobals // an interpolation, fixed
var tolerances = interp[computed.FitTolerance]{
	lerp: func(a, b computed.FitTolerance, t float32) (computed.FitTolerance, bool) {
		if a.Normal || a.Infinite || b.Normal || b.Infinite {
			return a, false
		}
		l, ok := sizeLength.lerp(a.Length, b.Length, t)
		return computed.FitTolerance{Length: l}, ok
	},
	equal: same[computed.FitTolerance],
	add: func(a, b computed.FitTolerance, accumulate bool) (computed.FitTolerance, bool) {
		if a.Normal || a.Infinite || b.Normal || b.Infinite {
			return a, false
		}
		l, ok := sizeLength.add(a.Length, b.Length, accumulate)
		return computed.FitTolerance{Length: l}, ok
	},
}

var (
	_ = writes("grid-lanes-direction", lanesDirectionText, always)
	_ = writes("fit-tolerance", fitToleranceText, whileMoving)
)

// lanesDirectionText is grid-lanes-direction as getComputedStyle writes
// it: fill-reverse before track-reverse.
func lanesDirectionText(s *computed.Computed) string {
	d := s.Lanes
	if d.Normal {
		return kwNormal
	}
	words := []string{kwColumn}
	if d.Row {
		words[0] = kwRow
	}
	if d.FillReverse {
		words = append(words, kwFillReverse)
	}
	if d.TrackReverse {
		words = append(words, kwTrackReverse)
	}
	return strings.Join(words, " ")
}

func fitToleranceText(s *computed.Computed) string {
	f := s.FitTolerance
	switch {
	case f.Normal:
		return kwNormal
	case f.Infinite:
		return kwInfinite
	}
	return gridLengthText(f.Length)
}
