package cascade

import (
	"math"
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// refusedTransform reports whether specified, the value of a property that moves, turns
// or scales what is drawn, holds what is no length, angle or number where it takes one.
func refusedTransform(specified any) bool {
	switch value := specified.(type) {
	case []values.TransformOp:
		return slices.ContainsFunc(value, refusedFunction)
	case values.Translation:
		return refusedTranslation(value)
	case values.Rotation:
		return refusedRotation(value)
	case values.Scaling:
		return slices.ContainsFunc(value.Nums, refusedNumber)
	case values.Origin:
		return refusedOffset(value.X) || refusedOffset(value.Y)
	default:
		return false
	}
}

func refusedFunction(function values.TransformOp) bool {
	for i, arg := range function.Args {
		taken := values.TransformArgOf(function.Name, i)
		if !taken.Takes(arg) || !arg.Finite() {
			return true
		}
	}

	return false
}

// refusedTranslation reports a translation by what is no length, or towards the viewer by
// a percentage.
func refusedTranslation(translation values.Translation) bool {
	if slices.ContainsFunc(translation.Lengths, refusedOffset) {
		return true
	}
	if len(translation.Lengths) < 3 {
		return false
	}

	depth := translation.Lengths[2].Dim()

	return depth.HasPercent()
}

func refusedRotation(rotation values.Rotation) bool {
	if rotation.None {
		return false
	}

	offAxis := slices.ContainsFunc(rotation.Axis[:], func(number float32) bool {
		return math.IsNaN(float64(number)) || math.IsInf(float64(number), 0)
	})

	return offAxis || !rotation.Deg.IsAngle() || !rotation.Deg.Finite()
}

func refusedNumber(number values.Dim) bool {
	return !number.IsNumber() || !number.Finite()
}

// refusedOffset reports a size that is no length or percentage.
func refusedOffset(size values.Size) bool {
	return size.Kind() != computed.Fixed || size.Sized() != nil || !size.Dim().Finite()
}
