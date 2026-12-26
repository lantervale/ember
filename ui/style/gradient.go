package style

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// Angle is how far something turns, clockwise. It is made by name: Deg.
type Angle = values.Dim

// Deg is an angle in degrees, 360 to a turn.
//
//go:noinline
func Deg(degrees float64) Angle {
	return values.Degrees(degrees)
}

// ColorStop is a colour a gradient passes through: Stop, StopAt.
type ColorStop = values.Stop

// Stop is a colour of a gradient with no place of its own: the first stands at the
// start, the last at the end, the others evenly between those beside them.
//
//go:noinline
func Stop(colour AnyColor) ColorStop {
	return ColorStop{Colour: colour}
}

// StopAt is a colour of a gradient and how far along its line it stands. Two stops at
// one place make a sharp edge.
//
//go:noinline
func StopAt(colour AnyColor, at Size) ColorStop {
	return ColorStop{
		Colour: colour,
		At:     at,
		Placed: true,
	}
}

// Hint is a transition hint between two colour stops: where it stands along the
// line, their blend is halfway, nearer the first before it and the second after.
//
//go:noinline
func Hint(at Size) ColorStop {
	return ColorStop{
		At:     at,
		Placed: true,
		Hint:   true,
	}
}

// GradientLine is which way a linear gradient goes: ToBottom, ToTop, ToLeft, ToRight,
// a corner (ToTopLeft…), or Along an angle; In or InHue names the colour space its
// colours mix in.
type GradientLine struct {
	angle  Angle
	angled bool
	toward bool
	corner [2]int8
	side   float32
	method *values.Interpolation
}

// ToBottom goes down the box, as a linear gradient does where nothing is said.
//
//nolint:gochecknoglobals // a constant of a struct type
var ToBottom = GradientLine{}

// Along goes at an angle from straight up, clockwise: Deg(90) is to the right.
//
//go:noinline
func Along(angle Angle) GradientLine {
	return GradientLine{
		angle:  angle,
		angled: true,
	}
}

// LinearGradient is a picture that goes from colour to colour along line. It takes
// two stops or more.
//
//go:noinline
func LinearGradient(line GradientLine, stops ...ColorStop) Image {
	gradient := values.Gradient{
		Kind:      computed.LinearGradient,
		Angled:    line.angled,
		Toward:    line.toward,
		Corner:    line.corner,
		SideAngle: line.side,
		Method:    line.method,
		Legacy:    allLegacy(stops),
		Stops:     slices.Clone(stops),
	}
	if line.angled {
		angle := line.angle
		gradient.Angle = &angle
	}

	return gradientImage(gradient)
}

// RadialShape is the shape a radial gradient grows in and how far: Ellipse or Circle,
// to the farthest corner, or EllipseTo and CircleTo an extent; At places its centre,
// In or InHue names the colour space its colours mix in.
type RadialShape struct {
	circle bool
	size   computed.RadialSize
	sizes  []Size
	at     *values.Position
	method *values.Interpolation
}

// Ellipse has the proportions of the box, and reaches its farthest corner.
//
//nolint:gochecknoglobals // a constant of a struct type
var Ellipse = RadialShape{}

// RadialGradient is a picture that goes from colour to colour from its centre out. It
// takes two stops or more.
//
//go:noinline
func RadialGradient(shape RadialShape, stops ...ColorStop) Image {
	return gradientImage(values.Gradient{
		Kind:   computed.RadialGradient,
		Circle: shape.circle,
		Size:   shape.size,
		Sizes:  slices.Clone(shape.sizes),
		At:     shape.at,
		Method: shape.method,
		Legacy: allLegacy(stops),
		Stops:  slices.Clone(stops),
	})
}

func gradientImage(gradient values.Gradient) Image {
	return Image{
		Kind:     values.ImageGradient,
		Gradient: &gradient,
	}
}

// allLegacy reports whether every stop is in a colour CSS mixes in sRGB, its older
// ones. One that is not has the gradient mixed in Oklab.
func allLegacy(stops []ColorStop) bool {
	modern := func(stop ColorStop) bool { return stop.Colour.Modern }

	return !slices.ContainsFunc(stops, modern)
}
