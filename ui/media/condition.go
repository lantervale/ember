package media

import "github.com/lantervale/ember/internal/conditions"

// Condition is what a rule asks of the medium its Document is shown on, given to the
// rule's When. Its zero value never holds, and neither does its Not.
type Condition = conditions.Condition

// MinWidth holds in a viewport at least points wide.
func MinWidth(points float64) Condition { return atLeast(conditions.Width, points) }

// MaxWidth holds in a viewport at most points wide.
func MaxWidth(points float64) Condition { return atMost(conditions.Width, points) }

// MinHeight holds in a viewport at least points high.
func MinHeight(points float64) Condition { return atLeast(conditions.Height, points) }

// MaxHeight holds in a viewport at most points high.
func MaxHeight(points float64) Condition { return atMost(conditions.Height, points) }

// Dark holds while the Document is asked to be dark, by the user or the program.
func Dark() Condition { return conditions.Is(conditions.ColorScheme, "dark") }

// ReducedMotion holds while the user asks for less movement.
func ReducedMotion() Condition { return conditions.Is(conditions.ReducedMotion, "reduce") }

// ForcedColors holds while the system gives every program its own few colours.
func ForcedColors() Condition { return conditions.Is(conditions.ForcedColors, "active") }

// CoarsePointer holds while the pointer is a finger on a screen, which hits a small target
// badly.
func CoarsePointer() Condition { return conditions.Is(conditions.Pointer, "coarse") }

// CanHover holds where something can point without pressing, a mouse beside a touchscreen
// included. A phone's page does not hold it.
func CanHover() Condition { return conditions.Is(conditions.AnyHover, "hover") }

// All holds while each of the given conditions does, always with none.
func All(given ...Condition) Condition { return conditions.All(given...) }

// Any holds while one of the given conditions does, never with none.
func Any(given ...Condition) Condition { return conditions.AnyOf(given...) }

// Not holds while condition does not.
func Not(condition Condition) Condition { return conditions.Not(condition) }

func atLeast(feature *conditions.Feature, points float64) Condition {
	return conditions.Within(
		feature,
		conditions.NewBound(conditions.GreaterOrEqual, conditions.Number(points)),
	)
}

func atMost(feature *conditions.Feature, points float64) Condition {
	return conditions.Within(
		feature,
		conditions.NewBound(conditions.LessOrEqual, conditions.Number(points)),
	)
}
