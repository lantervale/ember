//ember:token-free
package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// filtersDeclared is a list of filter functions as a declaration says it; "" for one
// holding a url(), which is written as it was read.
func filtersDeclared(filters []values.Filter) string {
	if len(filters) == 0 {
		return kwNone
	}

	texts := make([]string, len(filters))
	for i, filter := range filters {
		if filter.Kind == computed.FilterURL {
			return ""
		}
		texts[i] = filterName(filter.Kind) + "(" + filterArgDeclared(filter) + ")"
	}

	return strings.Join(texts, " ")
}

func filterArgDeclared(filter values.Filter) string {
	switch {
	case filter.Kind == computed.DropShadow:
		return shadowDeclared(filter.Shadow)
	case !filter.Given:
		return ""
	case filter.Kind == computed.Blur:
		return sizeDeclared(filter.Length)
	case filter.Kind == computed.HueRotate:
		return angleDeclared(filter.Amount)
	default:
		return numberDeclared(filter.Amount)
	}
}

// clipShapeDeclared is a shape as a declaration says it; "" for one that Go has no name
// for, which is written as it was read.
func clipShapeDeclared(shape values.Shape) string {
	var args string
	switch shape.Shape {
	case computed.ShapeNone:
		if shape.Box != computed.ShapeBoxUnset || shape.Ref != "" {
			return ""
		}

		return kwNone
	case computed.ShapeInset:
		args = insetDeclared(shape.Inset)
	case computed.ShapeCircle:
		args = centredDeclared(shape.Radius[:1], shape.At)
	case computed.ShapeEllipse:
		args = centredDeclared(shape.Radius[:], shape.At)
	case computed.ShapePolygon:
		args = pointsDeclared(shape.Points)
	case computed.ShapePath, computed.ShapeShape:
		return ""
	}

	return shapeNames[shape.Shape] + "(" + args + ")"
}

// insetDeclared is the four sides of an inset, one left out where it is the one across
// from it, or the first.
func insetDeclared(sides [4]specifiedLength) string {
	texts := make([]string, len(sides))
	for i, side := range sides {
		texts[i] = sizeDeclared(side)
	}

	across := [...]int{0, 0, 0, 1}
	for last := len(texts) - 1; last > 0 && texts[last] == texts[across[last]]; last-- {
		texts = slices.Delete(texts, last, last+1)
	}

	return strings.Join(texts, " ")
}

// centredDeclared is the radii of a circle or an ellipse, then its centre.
func centredDeclared(radii []values.Radius, centre [2]specifiedLength) string {
	var text strings.Builder
	for _, radius := range radii {
		text.WriteString(sizeDeclared(radius.Length) + " ")
	}

	return text.String() + "at " + pointDeclared(centre)
}

func pointsDeclared(points [][2]specifiedLength) string {
	texts := make([]string, len(points))
	for i, point := range points {
		texts[i] = pointDeclared(point)
	}

	return strings.Join(texts, ", ")
}

func pointDeclared(point [2]specifiedLength) string {
	return sizeDeclared(point[0]) + " " + sizeDeclared(point[1])
}
