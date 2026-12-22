package computed

import (
	"math"

	"github.com/lantervale/ember/geom"
)

// Matrix4 is a 3D transform, its entries in the order of matrix3d()'s
// arguments: column by column, the translation in 12, 13 and 14.
type Matrix4 [16]float64

// Identity4 is the transform that moves nothing.
func Identity4() Matrix4 {
	return Matrix4{0: 1, 5: 1, 10: 1, 15: 1}
}

// Times is m then o: o applied first, as a transform list reads.
func (m Matrix4) Times(o Matrix4) Matrix4 {
	var out Matrix4
	for col := range 4 {
		for row := range 4 {
			var sum float64
			for k := range 4 {
				sum += m[k*4+row] * o[col*4+k]
			}
			out[col*4+row] = sum
		}
	}
	return out
}

// Is2D reports whether m moves nothing out of the page: matrix() writes
// it.
func (m Matrix4) Is2D() bool {
	for _, i := range []int{2, 3, 6, 7, 8, 9, 11, 14} {
		if m[i] != 0 {
			return false
		}
	}
	return m[10] == 1 && m[15] == 1
}

// Matrix4 is op on a border box of size, false for a translation by a
// percentage other than zero while size is not known.
func (op TransformOp) Matrix4(size geom.Vec2, known bool) (Matrix4, bool) {
	m := Identity4()
	a := op.A
	switch op.Kind {
	case Translate:
		if !known && (op.X.Percent != 0 || op.Y.Percent != 0) {
			return m, false
		}
		x, _ := op.X.Resolve(size.X)
		y, _ := op.Y.Resolve(size.Y)
		m[12], m[13], m[14] = float64(x), float64(y), float64(op.Depth)
	case ScaleOp:
		m[0], m[5], m[10] = float64(a[0]), float64(a[1]), float64(1+op.Depth)
	case Rotate:
		m = rotation4(op.Axis, float64(a[0]))
	case Skew:
		m[4] = math.Tan(float64(a[0]))
		m[1] = math.Tan(float64(a[1]))
	case Matrix:
		m[0], m[1], m[4], m[5], m[12], m[13] = float64(a[0]), float64(a[1]), float64(a[2]), float64(a[3]),
			float64(a[4]), float64(a[5])
	case Perspective:
		if a[0] != 0 {
			m[11] = -1 / float64(a[0])
		}
	case Matrix3D:
		for i, v := range op.M {
			m[i] = float64(v)
		}
	}
	return m, true
}

// rotation4 is a turn of rad radians about axis, z for an axis of zero
// length, as rotate3d() makes it.
func rotation4(axis [3]float32, rad float64) Matrix4 {
	x, y, z := float64(axis[0]), float64(axis[1]), float64(axis[2])
	length := math.Sqrt(x*x + y*y + z*z)
	if length == 0 {
		x, y, z, length = 0, 0, 1, 1
	}
	x, y, z = x/length, y/length, z/length

	sin, cos := math.Sincos(rad / 2)
	sq := sin * sin
	sc := sin * cos

	m := Identity4()
	m[0] = 1 - 2*(y*y+z*z)*sq
	m[1] = 2 * (x*y*sq + z*sc)
	m[2] = 2 * (x*z*sq - y*sc)
	m[4] = 2 * (x*y*sq - z*sc)
	m[5] = 1 - 2*(x*x+z*z)*sq
	m[6] = 2 * (y*z*sq + x*sc)
	m[8] = 2 * (x*z*sq + y*sc)
	m[9] = 2 * (y*z*sq - x*sc)
	m[10] = 1 - 2*(x*x+y*y)*sq
	return m
}
