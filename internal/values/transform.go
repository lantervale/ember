package values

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
