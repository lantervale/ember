package style

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// TransformFunction is one change to where an element is drawn, such as RotateZ or
// TranslateX. A length in it may be a percentage, of the element's own border box.
type TransformFunction = values.TransformOp

// TranslateX moves an element to the right.
//
//go:noinline
func TranslateX(x Size) TransformFunction {
	return transformBy(values.TransformTranslateX, lengthOf(x))
}

// TranslateY moves an element down.
//
//go:noinline
func TranslateY(y Size) TransformFunction {
	return transformBy(values.TransformTranslateY, lengthOf(y))
}

// TranslateXY moves an element x to the right and y down: translate() in CSS.
//
//go:noinline
func TranslateXY(x, y Size) TransformFunction {
	return transformBy(values.TransformTranslate, lengthOf(x), lengthOf(y))
}

// TranslateZ moves an element towards the viewer, by a length and no percentage.
//
//go:noinline
func TranslateZ(z Size) TransformFunction {
	return transformBy(values.TransformTranslateZ, lengthOf(z))
}

// Translate3D is TranslateXY and TranslateZ in one.
//
//go:noinline
func Translate3D(x, y, z Size) TransformFunction {
	return transformBy(values.TransformTranslate3D, lengthOf(x), lengthOf(y), lengthOf(z))
}

// ScaleX makes an element factor times as wide. Below 0 it is mirrored too.
//
//go:noinline
func ScaleX(factor float64) TransformFunction {
	return transformBy(values.TransformScaleX, values.Num(factor))
}

// ScaleY makes an element factor times as high.
//
//go:noinline
func ScaleY(factor float64) TransformFunction {
	return transformBy(values.TransformScaleY, values.Num(factor))
}

// ScaleXY makes an element x times as wide and y times as high: scale() in CSS.
//
//go:noinline
func ScaleXY(x, y float64) TransformFunction {
	return transformBy(values.TransformScale, values.Num(x), values.Num(y))
}

// ScaleZ makes an element factor times as deep, which shows once it is turned out of
// its plane.
//
//go:noinline
func ScaleZ(factor float64) TransformFunction {
	return transformBy(values.TransformScaleZ, values.Num(factor))
}

// Scale3D is ScaleXY and ScaleZ in one.
//
//go:noinline
func Scale3D(x, y, z float64) TransformFunction {
	return transformBy(values.TransformScale3D, values.Num(x), values.Num(y), values.Num(z))
}

// RotateX turns an element round the axis across it, its top going away.
//
//go:noinline
func RotateX(angle Angle) TransformFunction {
	return transformBy(values.TransformRotateX, angle)
}

// RotateY turns an element round the axis down it, its right going away.
//
//go:noinline
func RotateY(angle Angle) TransformFunction {
	return transformBy(values.TransformRotateY, angle)
}

// RotateZ turns an element in its own plane, round its transform origin: rotate() in
// CSS.
//
//go:noinline
func RotateZ(angle Angle) TransformFunction {
	return transformBy(values.TransformRotate, angle)
}

// Rotate3D turns an element round the axis that goes from its transform origin to x,
// y, z.
//
//go:noinline
func Rotate3D(x, y, z float64, angle Angle) TransformFunction {
	return transformBy(values.TransformRotate3D, values.Num(x), values.Num(y), values.Num(z), angle)
}

// Skew slants an element, by x along its width and y along its height.
//
//go:noinline
func Skew(x, y Angle) TransformFunction {
	return transformBy(values.TransformSkew, x, y)
}

// SkewX slants an element along its width.
//
//go:noinline
func SkewX(angle Angle) TransformFunction {
	return transformBy(values.TransformSkewX, angle)
}

// SkewY slants an element along its height.
//
//go:noinline
func SkewY(angle Angle) TransformFunction {
	return transformBy(values.TransformSkewY, angle)
}

// Matrix is a change of the plane by its matrix: a point x, y is drawn at
// a*x + c*y + e, b*x + d*y + f.
//
//go:noinline
func Matrix(a, b, c, d, e, f float64) TransformFunction {
	return matrixOf(values.TransformMatrix, a, b, c, d, e, f)
}

// Matrix3D is a change of space by its matrix, column by column.
//
//go:noinline
func Matrix3D(entries [16]float64) TransformFunction {
	return matrixOf(values.TransformMatrix3D, entries[:]...)
}

func matrixOf(name string, entries ...float64) TransformFunction {
	function := transformBy(name)
	for _, entry := range entries {
		function.Args = append(function.Args, values.Num(entry))
		function.Raw = append(function.Raw, float32(entry))
	}

	return function
}

func transformBy(name string, args ...values.Dim) TransformFunction {
	return TransformFunction{
		Name: name,
		Args: args,
	}
}

// isLength reports whether size is a length or a percentage, and none the content or the
// container gives.
func isLength(size Size) bool {
	return size.Kind() == computed.Fixed && size.Sized() == nil
}

// lengthOf is the length or the percentage size is, a plain 0 for one that is neither,
// which no transform takes for a length.
func lengthOf(size Size) values.Dim {
	if !isLength(size) {
		return values.Dim{}
	}

	percent, _ := size.Percent()
	if size == Percent(percent) {
		return values.Pct(percent)
	}

	return size.Dim()
}

// TransformNone draws an element at its place in the layout.
//
//nolint:gochecknoglobals // a constant of a slice type, always nil
var TransformNone []TransformFunction

// Transforms are functions, each applied in the space the ones before it left.
//
//go:noinline
func Transforms(functions ...TransformFunction) []TransformFunction {
	return transformList(functions)
}

// TransformValue is what Transform is given: one function, several (Transforms),
// TransformNone, a keyword of the cascade, or a late value.
type TransformValue interface {
	TransformFunction | []TransformFunction | Keyword | *Late[[]TransformFunction]
}

// Transform is how an element is drawn away from its place in the layout, which keeps
// its room. An empty list leaves it there.
//
//go:noinline
func Transform[V TransformValue](value V) Declaration {
	functions := any(value)
	switch given := functions.(type) {
	case TransformFunction:
		functions = []TransformFunction{given}
	case []TransformFunction:
		functions = transformList(given)
	}

	return declare[[]TransformFunction]("transform", functions)
}

// transformList is a copy of functions, nil for an empty list, which is none.
func transformList(functions []TransformFunction) []TransformFunction {
	if len(functions) == 0 {
		return nil
	}

	return slices.Clone(functions)
}

// TransformOrigin is the point an element is turned, scaled and slanted round, x along
// the width of its border box and y along its height. It is the middle by default.
//
//go:noinline
func TransformOrigin(x, y AxisPlace) Declaration {
	origin := values.Origin{
		X: placeFromStart(x),
		Y: placeFromStart(y),
	}

	return declare[values.Origin]("transform-origin", origin)
}

// placeFromStart is place as an offset from the start of its axis.
func placeFromStart(place AxisPlace) Size {
	if !place.FromEnd || !isLength(place.Offset) {
		return place.Offset
	}

	end := Percent(100)
	offset, _ := end.Dim().Add(place.Offset.Dim(), -1)

	return values.NewSize(computed.Fixed, offset).Summed()
}
