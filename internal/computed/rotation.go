package computed

import (
	"math"

	"github.com/lantervale/ember/geom"
)

// flatRotation is the turn of deg degrees about axis as the page shows
// it: the x and y rows of its 3D rotation, z dropped. About z it is the
// turn itself; about an axis of zero length, nothing.
func flatRotation(axis [3]float32, deg float32) geom.Transform2D {
	x, y, z := float64(axis[0]), float64(axis[1]), float64(axis[2])
	length := math.Sqrt(x*x + y*y + z*z)
	if length == 0 {
		return geom.Identity2D()
	}
	x, y, z = x/length, y/length, z/length

	turn := float64(deg) * math.Pi / 180
	sin, cos := math.Sincos(turn)
	rest := 1 - cos

	xx := cos + x*x*rest
	xy := x*y*rest + z*sin
	yx := x*y*rest - z*sin
	yy := cos + y*y*rest

	return geom.Transform2D{
		X: geom.V2(float32(xx), float32(xy)),
		Y: geom.V2(float32(yx), float32(yy)),
	}
}
