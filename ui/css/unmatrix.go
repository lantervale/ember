//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/ui/internal/computed"
)

// decomposed3D is a 3D matrix as CSS Transforms 2 decomposes it to
// interpolate: perspective, translation, a turn as a quaternion, skews
// and scales.
type decomposed3D struct {
	perspective [4]float64
	translate   [3]float64
	turn        quaternion
	skew        [3]float64
	scale       [3]float64
}

type vec3 [3]float64

func (v vec3) length() float64 { return math.Sqrt(v.dot(v)) }

func (v vec3) dot(o vec3) float64 { return v[0]*o[0] + v[1]*o[1] + v[2]*o[2] }

func (v vec3) scaled(f float64) vec3 { return vec3{v[0] * f, v[1] * f, v[2] * f} }

func (v vec3) less(o vec3, f float64) vec3 { return vec3{v[0] - o[0]*f, v[1] - o[1]*f, v[2] - o[2]*f} }

func (v vec3) cross(o vec3) vec3 {
	return vec3{v[1]*o[2] - v[2]*o[1], v[2]*o[0] - v[0]*o[2], v[0]*o[1] - v[1]*o[0]}
}

// at is m's entry in column col and row row, as the spec's matrix[col][row].
func at(m computed.Matrix4, col, row int) float64 { return m[col*4+row] }

// decompose3D is m decomposed as the spec's unmatrix does, false for a
// matrix that cannot be.
func decompose3D(m computed.Matrix4) (decomposed3D, bool) {
	var d decomposed3D
	if m[15] == 0 {
		return d, false
	}
	for i := range m {
		m[i] /= m[15]
	}

	flat := m
	flat[3], flat[7], flat[11], flat[15] = 0, 0, 0, 1
	if determinant(flat) == 0 {
		return d, false
	}

	d.perspective = [4]float64{0, 0, 0, 1}
	if m[3] != 0 || m[7] != 0 || m[11] != 0 {
		inverse, _ := inverted(flat)
		rhs := [4]float64{m[3], m[7], m[11], m[15]}
		for row := range 4 {
			column := [4]float64{inverse[row*4], inverse[row*4+1], inverse[row*4+2], inverse[row*4+3]}
			d.perspective[row] = rhs[0]*column[0] + rhs[1]*column[1] + rhs[2]*column[2] + rhs[3]*column[3]
		}
	}

	d.translate = [3]float64{m[12], m[13], m[14]}

	rows := [3]vec3{
		{at(m, 0, 0), at(m, 0, 1), at(m, 0, 2)},
		{at(m, 1, 0), at(m, 1, 1), at(m, 1, 2)},
		{at(m, 2, 0), at(m, 2, 1), at(m, 2, 2)},
	}

	d.scale[0] = rows[0].length()
	rows[0] = rows[0].scaled(1 / d.scale[0])

	d.skew[0] = rows[0].dot(rows[1])
	rows[1] = rows[1].less(rows[0], d.skew[0])
	d.scale[1] = rows[1].length()
	rows[1] = rows[1].scaled(1 / d.scale[1])
	d.skew[0] /= d.scale[1]

	d.skew[1] = rows[0].dot(rows[2])
	rows[2] = rows[2].less(rows[0], d.skew[1])
	d.skew[2] = rows[1].dot(rows[2])
	rows[2] = rows[2].less(rows[1], d.skew[2])
	d.scale[2] = rows[2].length()
	rows[2] = rows[2].scaled(1 / d.scale[2])
	d.skew[1] /= d.scale[2]
	d.skew[2] /= d.scale[2]

	if rows[0].dot(rows[1].cross(rows[2])) < 0 {
		for i := range 3 {
			d.scale[i] = -d.scale[i]
			rows[i] = rows[i].scaled(-1)
		}
	}

	d.turn = turnOf(rows)
	return d, true
}

// turnOf is the quaternion of the rotation whose rows are rows.
func turnOf(rows [3]vec3) quaternion {
	q := quaternion{
		x: 0.5 * math.Sqrt(max(1+rows[0][0]-rows[1][1]-rows[2][2], 0)),
		y: 0.5 * math.Sqrt(max(1-rows[0][0]+rows[1][1]-rows[2][2], 0)),
		z: 0.5 * math.Sqrt(max(1-rows[0][0]-rows[1][1]+rows[2][2], 0)),
		w: 0.5 * math.Sqrt(max(1+rows[0][0]+rows[1][1]+rows[2][2], 0)),
	}
	if rows[2][1] > rows[1][2] {
		q.x = -q.x
	}
	if rows[0][2] > rows[2][0] {
		q.y = -q.y
	}
	if rows[1][0] > rows[0][1] {
		q.z = -q.z
	}
	return q
}

// lerp is t of the way from d to o, the turn along the sphere.
func (d decomposed3D) lerp(o decomposed3D, t float64) decomposed3D {
	mix := func(a, b float64) float64 { return a + (b-a)*t }
	var out decomposed3D
	for i := range 4 {
		out.perspective[i] = mix(d.perspective[i], o.perspective[i])
	}
	for i := range 3 {
		out.translate[i] = mix(d.translate[i], o.translate[i])
		out.skew[i] = mix(d.skew[i], o.skew[i])
		out.scale[i] = mix(d.scale[i], o.scale[i])
	}
	out.turn = slerp(d.turn, o.turn, t)
	return out
}

// recomposed is the matrix d decomposes.
func (d decomposed3D) recomposed() computed.Matrix4 {
	m := computed.Identity4()
	m[3], m[7], m[11], m[15] = d.perspective[0], d.perspective[1], d.perspective[2], d.perspective[3]

	for col := range 4 {
		for k := range 3 {
			m[12+col] += d.translate[k] * m[k*4+col]
		}
	}

	m = m.Times(d.turn.matrix())

	if d.skew[2] != 0 {
		skew := computed.Identity4()
		skew[2*4+1] = d.skew[2]
		m = m.Times(skew)
	}
	if d.skew[1] != 0 {
		skew := computed.Identity4()
		skew[2*4+0] = d.skew[1]
		m = m.Times(skew)
	}
	if d.skew[0] != 0 {
		skew := computed.Identity4()
		skew[1*4+0] = d.skew[0]
		m = m.Times(skew)
	}

	for col := range 3 {
		for row := range 4 {
			m[col*4+row] *= d.scale[col]
		}
	}
	return m
}

// matrix is the rotation q turns by.
func (q quaternion) matrix() computed.Matrix4 {
	x, y, z, w := q.x, q.y, q.z, q.w
	m := computed.Identity4()
	m[0] = 1 - 2*(y*y+z*z)
	m[1] = 2 * (x*y + z*w)
	m[2] = 2 * (x*z - y*w)
	m[4] = 2 * (x*y - z*w)
	m[5] = 1 - 2*(x*x+z*z)
	m[6] = 2 * (y*z + x*w)
	m[8] = 2 * (x*z + y*w)
	m[9] = 2 * (y*z - x*w)
	m[10] = 1 - 2*(x*x+y*y)
	return m
}

func determinant(m computed.Matrix4) float64 {
	inverse, det := inverted(m)
	_ = inverse
	return det
}

// inverted is m's inverse and m's determinant, the inverse of no use
// when the determinant is zero.
func inverted(m computed.Matrix4) (computed.Matrix4, float64) {
	var inv computed.Matrix4
	inv[0] = m[5]*m[10]*m[15] - m[5]*m[11]*m[14] - m[9]*m[6]*m[15] + m[9]*m[7]*m[14] + m[13]*m[6]*m[11] -
		m[13]*m[7]*m[10]
	inv[4] = -m[4]*m[10]*m[15] + m[4]*m[11]*m[14] + m[8]*m[6]*m[15] - m[8]*m[7]*m[14] - m[12]*m[6]*m[11] +
		m[12]*m[7]*m[10]
	inv[8] = m[4]*m[9]*m[15] - m[4]*m[11]*m[13] - m[8]*m[5]*m[15] + m[8]*m[7]*m[13] + m[12]*m[5]*m[11] -
		m[12]*m[7]*m[9]
	inv[12] = -m[4]*m[9]*m[14] + m[4]*m[10]*m[13] + m[8]*m[5]*m[14] - m[8]*m[6]*m[13] - m[12]*m[5]*m[10] +
		m[12]*m[6]*m[9]
	inv[1] = -m[1]*m[10]*m[15] + m[1]*m[11]*m[14] + m[9]*m[2]*m[15] - m[9]*m[3]*m[14] - m[13]*m[2]*m[11] +
		m[13]*m[3]*m[10]
	inv[5] = m[0]*m[10]*m[15] - m[0]*m[11]*m[14] - m[8]*m[2]*m[15] + m[8]*m[3]*m[14] + m[12]*m[2]*m[11] -
		m[12]*m[3]*m[10]
	inv[9] = -m[0]*m[9]*m[15] + m[0]*m[11]*m[13] + m[8]*m[1]*m[15] - m[8]*m[3]*m[13] - m[12]*m[1]*m[11] +
		m[12]*m[3]*m[9]
	inv[13] = m[0]*m[9]*m[14] - m[0]*m[10]*m[13] - m[8]*m[1]*m[14] + m[8]*m[2]*m[13] + m[12]*m[1]*m[10] -
		m[12]*m[2]*m[9]
	inv[2] = m[1]*m[6]*m[15] - m[1]*m[7]*m[14] - m[5]*m[2]*m[15] + m[5]*m[3]*m[14] + m[13]*m[2]*m[7] -
		m[13]*m[3]*m[6]
	inv[6] = -m[0]*m[6]*m[15] + m[0]*m[7]*m[14] + m[4]*m[2]*m[15] - m[4]*m[3]*m[14] - m[12]*m[2]*m[7] +
		m[12]*m[3]*m[6]
	inv[10] = m[0]*m[5]*m[15] - m[0]*m[7]*m[13] - m[4]*m[1]*m[15] + m[4]*m[3]*m[13] + m[12]*m[1]*m[7] -
		m[12]*m[3]*m[5]
	inv[14] = -m[0]*m[5]*m[14] + m[0]*m[6]*m[13] + m[4]*m[1]*m[14] - m[4]*m[2]*m[13] - m[12]*m[1]*m[6] +
		m[12]*m[2]*m[5]
	inv[3] = -m[1]*m[6]*m[11] + m[1]*m[7]*m[10] + m[5]*m[2]*m[11] - m[5]*m[3]*m[10] - m[9]*m[2]*m[7] +
		m[9]*m[3]*m[6]
	inv[7] = m[0]*m[6]*m[11] - m[0]*m[7]*m[10] - m[4]*m[2]*m[11] + m[4]*m[3]*m[10] + m[8]*m[2]*m[7] -
		m[8]*m[3]*m[6]
	inv[11] = -m[0]*m[5]*m[11] + m[0]*m[7]*m[9] + m[4]*m[1]*m[11] - m[4]*m[3]*m[9] - m[8]*m[1]*m[7] +
		m[8]*m[3]*m[5]
	inv[15] = m[0]*m[5]*m[10] - m[0]*m[6]*m[9] - m[4]*m[1]*m[10] + m[4]*m[2]*m[9] + m[8]*m[1]*m[6] -
		m[8]*m[2]*m[5]

	det := m[0]*inv[0] + m[1]*inv[4] + m[2]*inv[8] + m[3]*inv[12]
	if det == 0 {
		return inv, 0
	}
	for i := range inv {
		inv[i] /= det
	}
	return inv, det
}
