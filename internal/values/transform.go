package values

import "math"

// TransformOp is one function of transform as declared: its name and its
// arguments as the maths of each, waiting for the element's units; raw are
// the plain numbers a matrix is written with, and none is perspective(none).
type TransformOp struct {
	Name string
	Args []Dim
	Raw  []float32
	None bool
}

// Translation is translate as declared: none, or one to three lengths, the
// third a plain length towards the viewer.
type Translation struct {
	None    bool
	Lengths []Size
}

// Rotation is rotate as declared: none, or an angle about an axis, z when
// none is written.
type Rotation struct {
	None bool
	Deg  Dim
	Axis [3]float32
}

// Scaling is scale as declared: none, or one to three numbers.
type Scaling struct {
	None bool
	Nums []Dim
}

// The names of the transform functions a TransformOp holds.
const (
	TransformTranslate   = "translate"
	TransformTranslateX  = "translatex"
	TransformTranslateY  = "translatey"
	TransformScale       = "scale"
	TransformScaleX      = "scalex"
	TransformScaleY      = "scaley"
	TransformRotate      = "rotate"
	TransformSkew        = "skew"
	TransformSkewX       = "skewx"
	TransformSkewY       = "skewy"
	TransformMatrix      = "matrix"
	TransformTranslateZ  = "translatez"
	TransformTranslate3D = "translate3d"
	TransformScaleZ      = "scalez"
	TransformScale3D     = "scale3d"
	TransformRotateX     = "rotatex"
	TransformRotateY     = "rotatey"
	TransformRotateZ     = "rotatez"
	TransformRotate3D    = "rotate3d"
	TransformPerspective = "perspective"
	TransformMatrix3D    = "matrix3d"
)

// TransformArg is what one argument of a transform function is.
type TransformArg uint8

const (
	ArgAngle TransformArg = iota
	ArgNumber
	// ArgLength is a length, and no percentage.
	ArgLength
	ArgLengthOrPercent
)

// TransformArgOf is what the transform function name takes at place i.
func TransformArgOf(name string, i int) TransformArg {
	switch name {
	case TransformTranslateZ, TransformPerspective:
		return ArgLength
	case TransformTranslate, TransformTranslateX, TransformTranslateY:
		return ArgLengthOrPercent
	case TransformTranslate3D:
		if i == 2 {
			return ArgLength
		}

		return ArgLengthOrPercent
	case TransformScale, TransformScaleX, TransformScaleY, TransformScaleZ, TransformScale3D,
		TransformMatrix, TransformMatrix3D:
		return ArgNumber
	case TransformRotate3D:
		if i < 3 {
			return ArgNumber
		}
	}

	return ArgAngle
}

// Takes reports whether dim is what the argument is.
func (a TransformArg) Takes(dim Dim) bool {
	switch a {
	case ArgNumber:
		return dim.IsNumber()
	case ArgLength:
		return dim.Type() == Length && !dim.HasPercent()
	case ArgLengthOrPercent:
		return dim.Type() == Length || dim.Type() == Percent
	case ArgAngle:
	}

	return dim.IsAngle()
}

// Finite reports whether every plain part of d is a number, and none an infinity.
func (d Dim) Finite() bool {
	for _, part := range []float64{d.Num, d.Px, d.Pct, d.Em, d.Rem, d.Fr, d.Deg} {
		if math.IsNaN(part) || math.IsInf(part, 0) {
			return false
		}
	}

	return true
}
