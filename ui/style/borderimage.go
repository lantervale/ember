package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// SliceSide is where a border's picture is cut, from one of its sides: SlicePixels
// or SlicePercent.
type SliceSide = computed.ImageSlice

// SlicePixels is a cut that many of the picture's pixels in from its side, from 0.
func SlicePixels(pixels float64) SliceSide {
	return SliceSide{V: float32(pixels)}
}

// SlicePercent is a cut a percentage of the picture's size in from its side, from
// 0: of its width for the left and right, of its height for the top and bottom.
func SlicePercent(percent float64) SliceSide {
	return SliceSide{V: float32(percent), Pct: true}
}

// BorderImageSliceKind is what BorderImageSlice takes: the four cuts that make a
// border's picture nine pieces, and whether the middle one is drawn.
type BorderImageSliceKind = values.ImageSlice

// SliceSides is a cut from each side, the middle piece left out.
func SliceSides(top, right, bottom, left SliceSide) BorderImageSliceKind {
	return BorderImageSliceKind{
		Sides: computed.Sides[SliceSide]{
			Top:    top,
			Right:  right,
			Bottom: bottom,
			Left:   left,
		},
	}
}

// SliceFill is a slice with its middle piece drawn too, over the element's
// background: one side's cut for the four, or a cut from each (SliceSides).
func SliceFill[S SliceSide | BorderImageSliceKind](slice S) BorderImageSliceKind {
	filled := sliceOf(slice)
	filled.Fill = true

	return filled
}

// sliceOf is slice, one side's cut for the four or a cut from each, as the engine
// keeps it.
func sliceOf[S SliceSide | BorderImageSliceKind](slice S) BorderImageSliceKind {
	switch given := any(slice).(type) {
	case SliceSide:
		return BorderImageSliceKind{Sides: computed.All(given)}
	case BorderImageSliceKind:
		return given
	default:
		return BorderImageSliceKind{}
	}
}

// BorderImageSliceValue is what BorderImageSlice is given: one side's cut for the
// four, a BorderImageSliceKind, a keyword of the cascade, or a late value.
type BorderImageSliceValue interface {
	SliceSide | BorderImageSliceKind | Keyword | *Late[BorderImageSliceKind]
}

// BorderImageSlice is how the picture of an element's border (BorderImageSource)
// is cut into its corners, its edges and its middle.
func BorderImageSlice[V BorderImageSliceValue](value V) Declaration {
	const name = "border-image-slice"

	side, all := any(value).(SliceSide)
	if all {
		return declare[BorderImageSliceKind](name, sliceOf(side))
	}

	return declare[BorderImageSliceKind](name, value)
}
