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

// Slice is the same cut from the four sides, the middle piece left out.
func Slice(all SliceSide) BorderImageSliceKind {
	return BorderImageSliceKind{Sides: computed.All(all)}
}

// SliceSides is a cut from each side, the middle piece left out.
func SliceSides(top, right, bottom, left SliceSide) BorderImageSliceKind {
	return BorderImageSliceKind{
		Sides: computed.Sides[SliceSide]{Top: top, Right: right, Bottom: bottom, Left: left},
	}
}

// SliceFill is slice with its middle piece drawn too, over the element's
// background.
func SliceFill(slice BorderImageSliceKind) BorderImageSliceKind {
	slice.Fill = true

	return slice
}

// BorderImageSliceValue is what BorderImageSlice is given: a BorderImageSliceKind,
// a keyword of the cascade, or a late value.
type BorderImageSliceValue interface {
	BorderImageSliceKind | Keyword | *Late[BorderImageSliceKind]
}

// BorderImageSlice is how the picture of an element's border (BorderImageSource)
// is cut into its corners, its edges and its middle.
func BorderImageSlice[V BorderImageSliceValue](value V) Declaration {
	return declare[BorderImageSliceKind]("border-image-slice", value)
}

// BorderImageWidthSide is how thick a border's picture is drawn on one side:
// ImageWidthTimes or ImageWidthOf.
type BorderImageWidthSide = values.ImageWidth

// ImageWidthTimes is times the width of the border on that side, from 0.
func ImageWidthTimes(times float64) BorderImageWidthSide {
	return BorderImageWidthSide{Times: true, Value: float32(times)}
}

// ImageWidthOf is a length, or a percentage of the border box's width for the left
// and right and of its height for the top and bottom, from 0; Auto for the size of
// the piece cut on that side.
func ImageWidthOf(size Size) BorderImageWidthSide {
	switch percent, isPercent := size.Percent(); {
	case size.Kind() == computed.Auto && size.Sized() == nil:
		return BorderImageWidthSide{Auto: true}
	case isPercent && size == Percent(percent):
		return BorderImageWidthSide{Pct: true, Value: float32(percent)}
	default:
		return BorderImageWidthSide{Length: size}
	}
}

// BorderImageWidthValue is what BorderImageWidth is given: one side's for the four,
// the top's, the right's, the bottom's and the left's, a keyword of the cascade, or
// a late value.
type BorderImageWidthValue interface {
	BorderImageWidthSide | [4]BorderImageWidthSide | Keyword | *Late[[4]BorderImageWidthSide]
}

// BorderImageWidth is how thick the picture of an element's border is drawn on each
// side, whatever the border's own width.
func BorderImageWidth[V BorderImageWidthValue](value V) Declaration {
	const name = "border-image-width"

	side, all := any(value).(BorderImageWidthSide)
	if all {
		return declare[[4]BorderImageWidthSide](name, [4]BorderImageWidthSide{side, side, side, side})
	}

	return declare[[4]BorderImageWidthSide](name, value)
}

// BorderImageRepeatKind is what BorderImageRepeat takes: how the piece of an edge,
// or the middle, fills its length.
type BorderImageRepeatKind = computed.ImageRepeat

// The ways a piece fills its length.
const (
	// SliceStretch stretches it over the whole length.
	SliceStretch = computed.RepeatStretch
	// SliceRepeat tiles it at its size from the middle, cut at both ends.
	SliceRepeat = computed.RepeatTile
	// SliceRound tiles it a whole number of times, scaled to fit.
	SliceRound = computed.RepeatRound
	// SliceSpace tiles it a whole number of times at its size, the room left
	// shared out between the tiles.
	SliceSpace = computed.RepeatSpace
)

// BorderImageRepeatValue is what BorderImageRepeat is given: one way for both
// axes, one across and one down, a keyword of the cascade, or a late value.
type BorderImageRepeatValue interface {
	BorderImageRepeatKind | [2]BorderImageRepeatKind | Keyword | *Late[[2]BorderImageRepeatKind]
}

// BorderImageRepeat is how the pieces of an element's border picture fill its
// edges: the top and bottom ones and the middle across, the left and right ones and
// the middle down.
func BorderImageRepeat[V BorderImageRepeatValue](value V) Declaration {
	const name = "border-image-repeat"

	both, one := any(value).(BorderImageRepeatKind)
	if one {
		return declare[[2]BorderImageRepeatKind](name, [2]BorderImageRepeatKind{both, both})
	}

	return declare[[2]BorderImageRepeatKind](name, value)
}
