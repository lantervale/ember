package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// ConicStart is where a conic gradient's colours start round its centre: FromTop,
// or From an angle; At places the centre, In or InHue names the colour space its
// colours mix in.
type ConicStart struct {
	angle  Angle
	angled bool
	at     *values.Position
	method *values.Interpolation
}

// FromTop starts straight up, as a conic gradient does where nothing is said.
//
//nolint:gochecknoglobals // a constant of a struct type
var FromTop = ConicStart{}

// From starts at an angle from straight up, clockwise.
//
//go:noinline
func From(angle Angle) ConicStart {
	return ConicStart{
		angle:  angle,
		angled: true,
	}
}

// At is the start with the centre x along the width and y along the height of
// the box, in place of the middle.
//
//go:noinline
func (s ConicStart) At(x, y AxisPlace) ConicStart {
	s.at = centre(x, y)

	return s
}

// In is the start with its colours mixed in space.
//
//go:noinline
func (s ConicStart) In(space MixSpace) ConicStart {
	s.method = mixIn(space, nil)

	return s
}

// InHue is the start with its colours mixed in the polar space, round the hue
// circle by hue.
//
//go:noinline
func (s ConicStart) InHue(space MixSpace, hue HueWay) ConicStart {
	s.method = mixIn(space, &hue)

	return s
}

// AngleStop is a colour a conic gradient passes through: ConicStop, ConicStopAt. It
// stands at an angle, never at a length, so a conic gradient takes no ColorStop.
type AngleStop struct {
	stop values.Stop
}

// ConicStop is a colour of a conic gradient with no place of its own: the first
// stands at the start, the last at the end of the turn, the others evenly between
// those beside them.
//
//go:noinline
func ConicStop(colour AnyColor) AngleStop {
	return AngleStop{stop: values.Stop{Colour: colour}}
}

// ConicStopAt is a colour of a conic gradient and how far round from the start it
// stands; a share of the turn is Turn(share).
//
//go:noinline
func ConicStopAt(colour AnyColor, at Angle) AngleStop {
	return AngleStop{stop: values.Stop{
		Colour: colour,
		Turn:   &at,
		Placed: true,
	}}
}

// ConicHint is a transition hint between two colour stops of a conic gradient:
// where it stands round the turn, their blend is halfway.
//
//go:noinline
func ConicHint(at Angle) AngleStop {
	return AngleStop{stop: values.Stop{
		Turn:   &at,
		Placed: true,
		Hint:   true,
	}}
}

// ConicGradient is a picture whose colours go round its centre from start. It takes
// two stops or more.
//
//go:noinline
func ConicGradient(start ConicStart, stops ...AngleStop) Image {
	plain := make([]values.Stop, len(stops))
	for i, stop := range stops {
		plain[i] = stop.stop
	}

	gradient := values.Gradient{
		Kind:   computed.ConicGradient,
		Angled: start.angled,
		At:     start.at,
		Method: start.method,
		Legacy: allLegacy(plain),
		Stops:  plain,
	}
	if start.angled {
		angle := start.angle
		gradient.Angle = &angle
	}

	return gradientImage(gradient)
}
