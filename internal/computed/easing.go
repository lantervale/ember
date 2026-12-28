package computed

import (
	"math"

	"github.com/lantervale/ember/ease"
)

// Easing is a timing function of a transition or an animation. The zero value
// is ease, what one that sets none runs with.
type Easing struct {
	Kind EasingKind
	// Curve are the control points of a CubicBezier, x1, y1, x2 and y2.
	Curve [4]float64
	// Steps is the number of steps of a Stepped easing, at least 1, and Jump
	// where it jumps.
	Steps int
	Jump  StepJump
}

// EasingKind is the form of an Easing: a named curve, a curve of its own, or
// steps.
type EasingKind uint8

const (
	Ease EasingKind = iota
	Linear
	EaseIn
	EaseOut
	EaseInOut
	CubicBezier
	Stepped
)

// StepJump is where a Stepped easing jumps: at the end of each step, at its
// start, at neither end or at both.
type StepJump uint8

const (
	JumpEnd StepJump = iota
	JumpStart
	JumpNone
	JumpBoth
	// StartWord jumps as JumpStart, and is written with the older word, start.
	StartWord
)

//nolint:gochecknoglobals // the curves of the named easings
var (
	easeCurve      = ease.CubicBezier(0.25, 0.1, 0.25, 1)
	easeInCurve    = ease.CubicBezier(0.42, 0, 1, 1)
	easeOutCurve   = ease.CubicBezier(0, 0, 0.58, 1)
	easeInOutCurve = ease.CubicBezier(0.42, 0, 0.58, 1)
)

// Func is e as the function a progress goes through.
func (e Easing) Func() ease.Func {
	switch e.Kind {
	case Linear:
		return ease.Linear
	case EaseIn:
		return easeInCurve
	case EaseOut:
		return easeOutCurve
	case EaseInOut:
		return easeInOutCurve
	case CubicBezier:
		return ease.CubicBezier(e.Curve[0], e.Curve[1], e.Curve[2], e.Curve[3])
	case Stepped:
		return steps(e.Steps, e.Jump)
	case Ease:
	}

	return easeCurve
}

// steps is the function of n steps that jump where jump says.
func steps(n int, jump StepJump) ease.Func {
	jumps := n
	switch jump {
	case JumpBoth:
		jumps = n + 1
	case JumpNone:
		jumps = max(n-1, 1)
	case JumpEnd, JumpStart, StartWord:
	}
	atStart := jump == JumpStart || jump == StartWord || jump == JumpBoth

	return func(t float32) float32 {
		step := math.Floor(float64(t) * float64(n))
		if atStart {
			step++
		}
		if t >= 0 && step < 0 {
			step = 0
		}

		return float32(min(step, float64(jumps)) / float64(jumps))
	}
}
