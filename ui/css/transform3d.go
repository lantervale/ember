package css

import (
	"math"
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	fnTranslateZ  = "translatez"
	fnTranslate3D = "translate3d"
	fnScaleZ      = "scalez"
	fnScale3D     = "scale3d"
	fnRotateX     = "rotatex"
	fnRotateY     = "rotatey"
	fnRotateZ     = "rotatez"
	fnRotate3D    = "rotate3d"
	fnPerspective = "perspective"
	fnMatrix3D    = "matrix3d"
)

// transformArg is what the argument at place i of the transform function
// name takes.
func transformArg(name string, i int) term {
	switch {
	case name == fnTranslateZ, name == fnTranslate3D && i == 2:
		return length
	case strings.HasPrefix(name, "translate"):
		return lengthPercent
	case strings.HasPrefix(name, "scale"):
		return dimTerm(allowNumber | allowPercent | noLength)
	case name == fnMatrix, name == fnMatrix3D, name == fnRotate3D && i < 3:
		return dimTerm(allowNumber | noLength)
	case name == fnPerspective:
		return either(words(kwNone), dimTerm(nonNegative))
	}
	return func(c Component) error {
		_, err := angle(c)
		return err
	}
}

// transformOp3D is the transform function name that moves the box out of
// the page, with its arguments a.
func (x *ctx) transformOp3D(name string, a []Component) computed.TransformOp {
	op := computed.TransformOp{X: computed.Px(0), Y: computed.Px(0)}
	switch name {
	case fnTranslateZ:
		op.Kind = computed.Translate
		op.Depth = x.px(a[0])
	case fnTranslate3D:
		op.Kind = computed.Translate
		op.X = x.length(a[0])
		op.Y = x.length(a[1])
		op.Depth = x.px(a[2])
	case fnScaleZ:
		op.Kind = computed.ScaleOp
		op.A[0], op.A[1] = 1, 1
		op.Depth = x.num(a[0]) - 1
	case fnScale3D:
		op.Kind = computed.ScaleOp
		op.A[0], op.A[1] = x.num(a[0]), x.num(a[1])
		op.Depth = x.num(a[2]) - 1
	case fnRotateX, fnRotateY, fnRotateZ:
		op.Kind = computed.Rotate
		op.A[0] = x.radians(a[0])
		op.Axis = namedAxes[name[len(name)-1:]]
	case fnRotate3D:
		op.Kind = computed.Rotate
		op.Axis = [3]float32{x.num(a[0]), x.num(a[1]), x.num(a[2])}
		op.A[0] = x.radians(a[3])
	case fnPerspective:
		op.Kind = computed.Perspective
		if !isWord(a[0], kwNone) {
			op.A[0] = x.px(a[0])
		}
	case fnMatrix3D:
		op.Kind = computed.Matrix3D
		for i := range op.M {
			op.M[i] = float32(a[i].Num)
		}
	}
	return op
}

func (x *ctx) radians(c Component) float32 {
	return float32(x.angle(c) * math.Pi / 180)
}

// lerpTurn is t of the way between two rotate3d()s: their angle about a
// shared axis, z for none, and the shortest way between two axes.
func lerpTurn(a, b computed.TransformOp, t float32) computed.TransformOp {
	from := turnOfOp(a)
	to := turnOfOp(b)
	r, _ := lerpRotation(from, to, t)
	return computed.TransformOp{Kind: computed.Rotate, A: [6]float32{r.Deg * math.Pi / 180}, Axis: r.Axis}
}

func turnOfOp(op computed.TransformOp) computed.Rotation {
	axis := op.Axis
	if axis == ([3]float32{}) {
		axis = namedAxes["z"]
	}
	deg := op.A[0] * 180 / math.Pi
	return computed.Rotation{Deg: deg, Axis: axis, Set: true}
}

// lerpPerspective moves the inverse of the distance, as Chrome does, none
// being an inverse of zero.
func lerpPerspective(a, b computed.TransformOp, t float32) computed.TransformOp {
	inverse := func(d float32) float32 {
		if d == 0 {
			return 0
		}
		return 1 / d
	}
	moved := lerpf(inverse(a.A[0]), inverse(b.A[0]), t)
	op := computed.TransformOp{Kind: computed.Perspective}
	if moved > 0 {
		op.A[0] = 1 / moved
	}
	return op
}

// lerpMatrix3D is t of the way between two matrix3d()s, decomposed.
func lerpMatrix3D(a, b computed.TransformOp, t float32) computed.TransformOp {
	ma, _ := a.Matrix4(geom.Vec2{}, true)
	mb, _ := b.Matrix4(geom.Vec2{}, true)
	return lerpMatrices(ma, mb, t, a, b)
}

// lerpMatrices is t of the way from ma to mb decomposed, a or b, the one
// halfway nearer, where either does not decompose.
func lerpMatrices(ma, mb computed.Matrix4, t float32, a, b computed.TransformOp) computed.TransformOp {
	da, okA := decompose3D(ma)
	db, okB := decompose3D(mb)
	if !okA || !okB {
		if t < 0.5 {
			return a
		}
		return b
	}
	m := da.lerp(db, float64(t)).recomposed()
	return matrix3DOp(m)
}

func matrix3DOp(m computed.Matrix4) computed.TransformOp {
	op := computed.TransformOp{Kind: computed.Matrix3D}
	for i, v := range m {
		op.M[i] = float32(v)
	}
	return op
}

// flatLists reports whether neither list moves the box out of the page:
// they then interpolate as 2D matrices.
func flatLists(lists ...[]computed.TransformOp) bool {
	for _, list := range lists {
		m, ok := listMatrix(list)
		if ok && !m.Is2D() {
			return false
		}
	}
	return true
}

// listMatrix is ops made one matrix, false while a percentage needs the
// box's size, which the style alone does not know.
func listMatrix(ops []computed.TransformOp) (computed.Matrix4, bool) {
	return listMatrixAt(ops, geom.Vec2{}, false)
}

// listMatrixAt is ops made one matrix on a border box of size, which
// resolves percentages when known.
func listMatrixAt(ops []computed.TransformOp, size geom.Vec2, known bool) (computed.Matrix4, bool) {
	m := computed.Identity4()
	for _, op := range ops {
		n, ok := op.Matrix4(size, known)
		if !ok {
			return m, false
		}
		m = m.Times(n)
	}
	return m, true
}

// lerpLists3D is t of the way between the lists past their first same
// functions, as decomposed 3D matrices; the lists switch halfway where a
// percentage leaves no matrix.
func lerpLists3D(pa, pb []computed.TransformOp, same int, t float32) []computed.TransformOp {
	ma, okA := listMatrix(pa[same:])
	mb, okB := listMatrix(pb[same:])
	if !okA || !okB {
		if t < 0.5 {
			return pa[same:]
		}
		return pb[same:]
	}
	da, okA := decompose3D(ma)
	db, okB := decompose3D(mb)
	if !okA || !okB {
		if t < 0.5 {
			return pa[same:]
		}
		return pb[same:]
	}
	m := da.lerp(db, float64(t)).recomposed()
	return []computed.TransformOp{matrix3DOp(m)}
}
