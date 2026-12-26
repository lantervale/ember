package style

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// BackgroundRepeatKind is what BackgroundRepeat takes: how a layer's picture
// fills each axis of its area.
type BackgroundRepeatKind = computed.BackgroundRepeat

// Tiling is how a picture fills one axis of its area, for RepeatXY.
type Tiling = computed.Tiling

// How a picture fills one axis of its area.
const (
	TileRepeat   = computed.TileRepeat
	TileNoRepeat = computed.TileNoRepeat
	TileSpace    = computed.TileSpace
	TileRound    = computed.TileRound
)

// The ways a layer's picture fills its area, as background-repeat names them.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	RepeatBoth  = RepeatXY(TileRepeat, TileRepeat)
	NoRepeat    = RepeatXY(TileNoRepeat, TileNoRepeat)
	RepeatX     = RepeatXY(TileRepeat, TileNoRepeat)
	RepeatY     = RepeatXY(TileNoRepeat, TileRepeat)
	RepeatSpace = RepeatXY(TileSpace, TileSpace)
	RepeatRound = RepeatXY(TileRound, TileRound)
)

// RepeatXY is a layer's picture filling its area x along x and y along y.
//
//go:noinline
func RepeatXY(x, y Tiling) BackgroundRepeatKind {
	return BackgroundRepeatKind{X: x, Y: y}
}

// BackgroundRepeatValue is what BackgroundRepeat is given: one
// BackgroundRepeatKind, one per layer (Layered), a keyword of the cascade, or
// a late value.
type BackgroundRepeatValue interface {
	BackgroundRepeatKind | []BackgroundRepeatKind | Keyword | *Late[[]BackgroundRepeatKind]
}

// BackgroundRepeat is how the pictures of an element's background fill their
// area, layer by layer.
//
//go:noinline
func BackgroundRepeat[V BackgroundRepeatValue](value V) Declaration {
	return declareLayered[BackgroundRepeatKind]("background-repeat", value)
}

// LayerSize is what BackgroundSize takes: the size of a layer's picture.
type LayerSize = values.LayerSize

// The sizes of a layer's picture that scale it whole.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// SizeCover is the smallest size covering the area, the picture's
	// proportions kept.
	SizeCover = LayerSize{Scale: computed.ScaleCover}
	// SizeContain is the largest size fitting in it.
	SizeContain = LayerSize{Scale: computed.ScaleContain}
)

// SizeOf is a layer's picture at width by height, Auto for either the
// picture's own size, or what keeps its proportions beside the other.
//
//go:noinline
func SizeOf(width, height Size) LayerSize {
	return LayerSize{Width: width, Height: height}
}

// LayerSizeValue is what BackgroundSize is given: one LayerSize, one per
// layer (Layered), a keyword of the cascade, or a late value.
type LayerSizeValue interface {
	LayerSize | []LayerSize | Keyword | *Late[[]LayerSize]
}

// BackgroundSize is the size of the pictures of an element's background,
// layer by layer.
//
//go:noinline
func BackgroundSize[V LayerSizeValue](value V) Declaration {
	return declareLayered[LayerSize]("background-size", value)
}

// Layered are the values of a layered property, one per layer, the first
// layer on top, a copy the caller's own slice leaves alone.
//
//go:noinline
func Layered[T BackgroundRepeatKind | LayerSize](layers ...T) []T {
	return slices.Clone(layers)
}

// AxisPlace is where a picture stands along one axis of its area: an offset
// from the axis's start (FromStart; the left or the top) or from its end
// (FromEnd; the right or the bottom), as CSS's background-position places
// it.
type AxisPlace = values.AxisPosition

// FromStart is a picture offset from the left or the top of its area.
//
//go:noinline
func FromStart(offset Size) AxisPlace {
	return AxisPlace{Offset: offset}
}

// FromEnd is a picture offset from the right or the bottom of its area.
//
//go:noinline
func FromEnd(offset Size) AxisPlace {
	return AxisPlace{Offset: offset, FromEnd: true}
}

// Where a picture stands along an axis by a word of CSS: left, top (AtStart),
// right, bottom (AtEnd) and center.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	AtStart  = FromStart(Percent(0))
	AtEnd    = FromStart(Percent(100))
	Centered = FromStart(Percent(50))
)

// BackgroundPosition is where the picture of an element's background stands
// in its area, x along the width and y along the height: the two longhands
// background-position-x and background-position-y, as CSS's shorthand gives
// them.
//
//go:noinline
func BackgroundPosition(x, y AxisPlace) Group {
	return Group{
		declare[[]AxisPlace]("background-position-x", []AxisPlace{x}),
		declare[[]AxisPlace]("background-position-y", []AxisPlace{y}),
	}
}

// LayerPlace is where the picture of one layer stands in its area: PlaceOf.
type LayerPlace struct {
	x, y AxisPlace
}

// PlaceOf is a picture placed x along the width and y along the height of its area.
//
//go:noinline
func PlaceOf(x, y AxisPlace) LayerPlace {
	return LayerPlace{x: x, y: y}
}

// BackgroundPositions is BackgroundPosition with a place for each picture of the
// background, the first on top; places fewer than the pictures start over. With none,
// each stands at the top left.
//
//go:noinline
func BackgroundPositions(places ...LayerPlace) Group {
	if len(places) == 0 {
		return BackgroundPosition(AtStart, AtStart)
	}

	across := make([]AxisPlace, len(places))
	down := make([]AxisPlace, len(places))
	for i, place := range places {
		across[i] = place.x
		down[i] = place.y
	}

	return Group{
		declare[[]AxisPlace]("background-position-x", across),
		declare[[]AxisPlace]("background-position-y", down),
	}
}

// ObjectPosition is where a replaced element's picture stands in its box, x
// along the width and y along the height.
//
//go:noinline
func ObjectPosition(x, y AxisPlace) Declaration {
	position := values.Position{X: x.Offset, Y: y.Offset, Right: x.FromEnd, Bottom: y.FromEnd}

	return declare[values.Position]("object-position", position)
}

// declareLayered is a layered property's declaration: one value is its one
// layer, and no layer at all is the one layer of the zero value.
//
//go:noinline
func declareLayered[T BackgroundRepeatKind | LayerSize, V any](name string, value V) Declaration {
	switch v := any(value).(type) {
	case T:
		return declare[[]T](name, []T{v})
	case []T:
		if len(v) == 0 {
			var zero T

			return declare[[]T](name, []T{zero})
		}
	}

	return declare[[]T](name, value)
}
