package style

import "github.com/lantervale/ember/internal/computed"

// RadialExtent is how far a radial gradient reaches from its centre: ClosestSide,
// ClosestCorner, FarthestSide or FarthestCorner, the default.
type RadialExtent = computed.RadialSize

// How far a radial gradient reaches.
const (
	ClosestSide    = computed.ClosestSide
	ClosestCorner  = computed.ClosestCorner
	FarthestSide   = computed.FarthestSide
	FarthestCorner = computed.FarthestCorner
)

// Circle is round, and reaches the farthest corner of the box.
//
//nolint:gochecknoglobals // a constant of a struct type
var Circle = RadialShape{circle: true}

// EllipseTo has the proportions of the box, and reaches extent.
//
//go:noinline
func EllipseTo(extent RadialExtent) RadialShape {
	return RadialShape{size: extent}
}

// CircleTo is round, and reaches extent.
//
//go:noinline
func CircleTo(extent RadialExtent) RadialShape {
	return RadialShape{circle: true, size: extent}
}

// CircleOf is round, of the radius written: a length, never a percentage.
//
//go:noinline
func CircleOf(radius Size) RadialShape {
	return RadialShape{sizes: []Size{radius}}
}

// EllipseOf has the radii written, across and down, each a length or a
// percentage of the box's own side.
//
//go:noinline
func EllipseOf(across, down Size) RadialShape {
	return RadialShape{sizes: []Size{across, down}}
}

// At is the shape with its centre x along the width and y along the height of
// the box, in place of the middle.
//
//go:noinline
func (s RadialShape) At(x, y AxisPlace) RadialShape {
	s.at = centre(x, y)

	return s
}

// In is the shape with its colours mixed in space.
//
//go:noinline
func (s RadialShape) In(space MixSpace) RadialShape {
	s.method = mixIn(space, nil)

	return s
}

// InHue is the shape with its colours mixed in the polar space, round the hue
// circle by hue.
//
//go:noinline
func (s RadialShape) InHue(space MixSpace, hue HueWay) RadialShape {
	s.method = mixIn(space, &hue)

	return s
}
