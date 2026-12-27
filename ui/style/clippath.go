package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// ClipShape is what ClipPath takes: the shape an element is seen through. It is made by
// name: InsetShape, CircleShape, EllipseShape, PolygonShape, ClipNone. A percentage in
// one is of the element's border box.
type ClipShape = values.Shape

// ClipNone shows the whole element.
//
//nolint:gochecknoglobals // a constant of a struct type
var ClipNone = ClipShape{}

// InsetShape is the rectangle left by taking off each side of the box, below 0 to go
// past it.
func InsetShape(top, right, bottom, left Size) ClipShape {
	square := [2]Size{Px(0), Px(0)}

	return ClipShape{
		Shape: computed.ShapeInset,
		Inset: [4]Size{top, right, bottom, left},
		Round: [4][2]Size{square, square, square, square},
	}
}

// CircleShape is the circle of that radius, its centre x along the width and y along the
// height of the box. The largest circle in the middle of a square box, whatever its size,
// is CircleShape(Percent(50), Centered, Centered).
func CircleShape(radius Size, x, y AxisPlace) ClipShape {
	shape := centredShape(computed.ShapeCircle, x, y)
	shape.Radius[0] = radiusOf(radius)

	return shape
}

// EllipseShape is the ellipse of the radii across and down, its centre x along the width
// and y along the height of the box.
func EllipseShape(across, down Size, x, y AxisPlace) ClipShape {
	shape := centredShape(computed.ShapeEllipse, x, y)
	shape.Radius = [2]values.Radius{radiusOf(across), radiusOf(down)}

	return shape
}

func centredShape(kind computed.ShapeKind, x, y AxisPlace) ClipShape {
	return ClipShape{
		Shape: kind,
		At:    [2]Size{placeFromStart(x), placeFromStart(y)},
		AtSet: true,
	}
}

func radiusOf(length Size) values.Radius {
	return values.Radius{
		Side:   computed.RadiusLength,
		Length: length,
	}
}

// ShapePoint is a corner of a PolygonShape: PointAt.
type ShapePoint struct {
	x, y Size
}

// PointAt is the point x from the left and y from the top of the box.
func PointAt(x, y Size) ShapePoint {
	return ShapePoint{x: x, y: y}
}

// PolygonShape is the shape of the straight lines from each corner to the next, and from
// the last to the first. With none, ClipPath refuses it.
func PolygonShape(corners ...ShapePoint) ClipShape {
	shape := ClipShape{Shape: computed.ShapePolygon}
	for _, corner := range corners {
		shape.Points = append(shape.Points, [2]Size{corner.x, corner.y})
	}

	return shape
}

// ClipPathValue is what ClipPath is given: a ClipShape, a keyword of the cascade, or a
// late value.
type ClipPathValue interface {
	ClipShape | Keyword | *Late[ClipShape]
}

// ClipPath is the shape an element and all it holds are seen through: nothing is drawn
// past it, nor touched by the pointer.
func ClipPath[V ClipPathValue](value V) Declaration {
	return declare[ClipShape](computed.PropClipPath, value)
}
