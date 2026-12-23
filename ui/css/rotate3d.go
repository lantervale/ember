//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/ui/internal/computed"
)

// lerpRotation is t of the way from a to b, as Chrome turns them: about
// their axis when they share one, none and a turn of zero taking the
// other's, and by the shortest way between two axes otherwise, the
// angle then measured about the axis of that moment.
func lerpRotation(a, b computed.Rotation, t float32) (computed.Rotation, bool) {
	if !a.Set && !b.Set {
		return a, true
	}
	a, b = alongEachOther(a, b)
	if sameAxis(a.Axis, b.Axis) {
		deg := lerpf(a.Deg, b.Deg, t)
		return computed.Rotation{Deg: deg, Axis: a.Axis, Set: true}, true
	}

	from := quaternionOf(a)
	to := quaternionOf(b)
	between := slerp(from, to, float64(t))
	return between.rotation(), true
}

// addRotation is b's turn after a's: their angles summed about a shared
// axis, the two turns made one otherwise.
func addRotation(a, b computed.Rotation, _ bool) (computed.Rotation, bool) {
	switch {
	case !a.Set:
		return b, true
	case !b.Set:
		return a, true
	}
	a, b = alongEachOther(a, b)
	if sameAxis(a.Axis, b.Axis) {
		return computed.Rotation{Deg: a.Deg + b.Deg, Axis: a.Axis, Set: true}, true
	}

	both := quaternionOf(b).times(quaternionOf(a))
	return both.rotation(), true
}

// alongEachOther gives none, and a turn of zero, the other's axis.
func alongEachOther(a, b computed.Rotation) (computed.Rotation, computed.Rotation) {
	if !a.Set || a.Deg == 0 {
		a = computed.Rotation{Axis: b.Axis, Set: true}
	}
	if !b.Set || b.Deg == 0 {
		b = computed.Rotation{Axis: a.Axis, Set: true}
	}
	return a, b
}

// sameAxis reports whether a and b point the same way.
func sameAxis(a, b [3]float32) bool {
	ua, okA := unit(a)
	ub, okB := unit(b)
	if !okA || !okB {
		return okA == okB
	}
	const near = 1e-6
	for i := range ua {
		if math.Abs(ua[i]-ub[i]) > near {
			return false
		}
	}
	return true
}

func unit(v [3]float32) ([3]float64, bool) {
	x, y, z := float64(v[0]), float64(v[1]), float64(v[2])
	length := math.Sqrt(x*x + y*y + z*z)
	if length == 0 {
		return [3]float64{}, false
	}
	return [3]float64{x / length, y / length, z / length}, true
}

// quaternion is a turn in 3D: x, y and z along its axis, w its cosine.
type quaternion struct{ x, y, z, w float64 }

func quaternionOf(r computed.Rotation) quaternion {
	axis, ok := unit(r.Axis)
	if !ok {
		return quaternion{w: 1}
	}
	half := float64(r.Deg) * math.Pi / 360
	sin, cos := math.Sincos(half)
	return quaternion{x: axis[0] * sin, y: axis[1] * sin, z: axis[2] * sin, w: cos}
}

// times is q's turn after o's.
func (q quaternion) times(o quaternion) quaternion {
	return quaternion{
		x: q.w*o.x + q.x*o.w + q.y*o.z - q.z*o.y,
		y: q.w*o.y - q.x*o.z + q.y*o.w + q.z*o.x,
		z: q.w*o.z + q.x*o.y - q.y*o.x + q.z*o.w,
		w: q.w*o.w - q.x*o.x - q.y*o.y - q.z*o.z,
	}
}

// slerp is t of the way from a to b along the sphere, as Chrome's
// quaternions go: past either end too.
func slerp(a, b quaternion, t float64) quaternion {
	dot := a.x*b.x + a.y*b.y + a.z*b.z + a.w*b.w
	dot = min(max(dot, -1), 1)
	const near = 1e-9
	if math.Abs(dot-1) < near {
		return a
	}

	theta := math.Acos(dot)
	sinTheta := math.Sqrt(1 - dot*dot)
	toward := math.Sin(t*theta) / sinTheta
	from := math.Cos(t*theta) - dot*toward

	return quaternion{
		x: a.x*from + b.x*toward,
		y: a.y*from + b.y*toward,
		z: a.z*from + b.z*toward,
		w: a.w*from + b.w*toward,
	}
}

// rotation is q as an angle about a unit axis, z for no turn.
func (q quaternion) rotation() computed.Rotation {
	w := min(max(q.w, -1), 1)
	half := math.Acos(w)
	sin := math.Sin(half)
	deg := float32(2 * half * 180 / math.Pi)

	const near = 1e-9
	if math.Abs(sin) < near {
		return computed.AboutZ(deg)
	}
	axis := [3]float32{float32(q.x / sin), float32(q.y / sin), float32(q.z / sin)}
	return computed.Rotation{Deg: deg, Axis: axis, Set: true}
}
