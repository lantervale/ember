package style

import (
	"math"

	"github.com/lantervale/ember/internal/values"
)

// Rad is an angle in radians, 2π to a turn. Every angle is held and written in
// degrees: Rad(math.Pi) is Deg(180).
//
//go:noinline
func Rad(radians float64) Angle {
	return values.Degrees(radians * (180 / math.Pi))
}

// Grad is an angle in gradians, 400 to a turn; Grad(100) is Deg(90).
//
//go:noinline
func Grad(gradians float64) Angle {
	return values.Degrees(gradians * 0.9)
}

// Turn is an angle in turns; Turn(0.25) is Deg(90).
//
//go:noinline
func Turn(turns float64) Angle {
	return values.Degrees(turns * 360)
}
