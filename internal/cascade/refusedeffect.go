package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// refusedEffect reports whether specified, how what an element draws is changed or cut,
// holds what no property takes there.
func refusedEffect(specified any) bool {
	switch value := specified.(type) {
	case []values.Filter:
		return slices.ContainsFunc(value, refusedFilter)
	case values.Shape:
		return refusedShape(&value)
	default:
		return false
	}
}

// refusedFilter reports a filter function by an amount under 0 or of the wrong kind, or
// for being no function at all.
func refusedFilter(filter values.Filter) bool {
	switch filter.Kind {
	case computed.Blur:
		return filter.Given && (notALength(filter.Length) || refusedReach(filter.Length))
	case computed.HueRotate:
		return !filter.Amount.IsAngle() || !filter.Amount.Finite()
	case computed.DropShadow:
		return refusedDropShadow(filter.Shadow.Lengths)
	case computed.Brightness, computed.Contrast, computed.Grayscale, computed.Invert,
		computed.OpacityFilter, computed.Saturate, computed.Sepia:
		return refusedNumber(filter.Amount) || !countsFromZero(filter.Amount)
	case computed.FilterURL:
		return false
	default:
		return true
	}
}

// refusedDropShadow reports the lengths of a drop shadow, across, down and its blur, by
// one that is none, or by a blur under 0.
func refusedDropShadow(lengths []values.Size) bool {
	if len(lengths) != dropShadowLengths {
		return true
	}

	return slices.ContainsFunc(lengths, notALength) ||
		slices.ContainsFunc(lengths, refusedOffset) ||
		refusedReach(lengths[dropShadowLengths-1])
}

// dropShadowLengths is how many lengths a drop shadow written in Go has.
const dropShadowLengths = 3

// refusedShape reports a basic shape by a place that is no length or percentage, by a
// radius under 0, or by no corner at all.
func refusedShape(shape *values.Shape) bool {
	switch shape.Shape {
	case computed.ShapeInset:
		return slices.ContainsFunc(shape.Inset[:], refusedOffset)
	case computed.ShapeCircle:
		return refusedRadius(shape.Radius[0]) || refusedPoint(shape.At)
	case computed.ShapeEllipse:
		return slices.ContainsFunc(shape.Radius[:], refusedRadius) || refusedPoint(shape.At)
	case computed.ShapePolygon:
		return len(shape.Points) == 0 || slices.ContainsFunc(shape.Points, refusedPoint)
	case computed.ShapeNone, computed.ShapePath, computed.ShapeShape:
	}

	return false
}

func refusedRadius(radius values.Radius) bool {
	return radius.Side == computed.RadiusLength && refusedReach(radius.Length)
}

func refusedPoint(point [2]values.Size) bool {
	return slices.ContainsFunc(point[:], refusedOffset)
}

// refusedReach reports a size that is no length or percentage of 0 or more.
func refusedReach(size values.Size) bool {
	return refusedOffset(size) || size.BelowZero()
}
