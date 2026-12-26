package style

import "github.com/lantervale/ember/internal/values"

// Translation is how far Translate moves an element: TranslateBy, TranslateBy3D or
// TranslateNone.
type Translation = values.Translation

// TranslateNone leaves an element where it is.
//
//nolint:gochecknoglobals // a constant of a struct type
var TranslateNone = Translation{None: true}

// TranslateBy is x to the right and y down.
//
//go:noinline
func TranslateBy(x, y Size) Translation {
	return Translation{Lengths: []Size{x, y}}
}

// TranslateBy3D is TranslateBy, and z towards the viewer, a length and no percentage.
//
//go:noinline
func TranslateBy3D(x, y, z Size) Translation {
	return Translation{Lengths: []Size{x, y, z}}
}

// TranslateValue is what Translate is given: a Translation, a keyword of the cascade, or
// a late value.
type TranslateValue interface {
	Translation | Keyword | *Late[Translation]
}

// Translate moves an element before Rotate, Scale and Transform do anything, each in a
// property of its own for a rule or a transition to change alone.
//
//go:noinline
func Translate[V TranslateValue](value V) Declaration {
	return declare[Translation]("translate", value)
}

// Rotation is how far Rotate turns an element: RotateBy, RotateAbout or RotateNone.
type Rotation = values.Rotation

// RotateNone leaves an element straight.
//
//nolint:gochecknoglobals // a constant of a struct type
var RotateNone = Rotation{None: true}

// RotateBy is a turn in the element's own plane.
//
//go:noinline
func RotateBy(angle Angle) Rotation {
	return RotateAbout(0, 0, 1, angle)
}

// RotateAbout is a turn round the axis that goes from the transform origin to x, y, z.
//
//go:noinline
func RotateAbout(x, y, z float64, angle Angle) Rotation {
	return Rotation{
		Deg:  angle,
		Axis: [3]float32{float32(x), float32(y), float32(z)},
	}
}

// RotateValue is what Rotate is given: a Rotation, a keyword of the cascade, or a late
// value.
type RotateValue interface {
	Rotation | Keyword | *Late[Rotation]
}

// Rotate turns an element, after Translate and before Scale and Transform.
//
//go:noinline
func Rotate[V RotateValue](value V) Declaration {
	return declare[Rotation]("rotate", value)
}

// Scaling is how many times larger Scale makes an element: ScaleBy, ScaleBy3D or
// ScaleNone.
type Scaling = values.Scaling

// ScaleNone leaves an element at its size.
//
//nolint:gochecknoglobals // a constant of a struct type
var ScaleNone = Scaling{None: true}

// ScaleBy is x times as wide and y times as high.
//
//go:noinline
func ScaleBy(x, y float64) Scaling {
	return Scaling{Nums: []Dim{values.Num(x), values.Num(y)}}
}

// ScaleBy3D is ScaleBy, and z times as deep.
//
//go:noinline
func ScaleBy3D(x, y, z float64) Scaling {
	return Scaling{Nums: []Dim{values.Num(x), values.Num(y), values.Num(z)}}
}

// ScaleValue is what Scale is given: a Scaling, a keyword of the cascade, or a late
// value.
type ScaleValue interface {
	Scaling | Keyword | *Late[Scaling]
}

// Scale makes an element larger or smaller, after Translate and Rotate and before
// Transform.
//
//go:noinline
func Scale[V ScaleValue](value V) Declaration {
	return declare[Scaling]("scale", value)
}
