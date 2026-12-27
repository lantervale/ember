//ember:token-free
package css

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// namesDeclared is a list of names as a declaration says it.
func namesDeclared(names []string) string {
	return strings.Join(names, ", ")
}

// timesDeclared is a list of times in seconds as a declaration says it.
func timesDeclared(seconds []float32) string {
	texts := make([]string, len(seconds))
	for i, time := range seconds {
		texts[i] = timeDeclared(time)
	}

	return strings.Join(texts, ", ")
}

// timeDeclared is a time in seconds, the calculation of one that is no number.
func timeDeclared(seconds float32) string {
	exact := float64(seconds)
	if math.IsNaN(exact) || math.IsInf(exact, 0) {
		return fnCalc + "(" + calcNumber(exact) + " * 1s)"
	}

	return strconv.FormatFloat(exact, 'f', -1, 32) + "s"
}

// behavioursDeclared is a list of transition-behavior as a declaration says it, each
// whether it is allow-discrete.
func behavioursDeclared(discrete []bool) string {
	texts := make([]string, len(discrete))
	for i, allowed := range discrete {
		texts[i] = kwNormal
		if allowed {
			texts[i] = kwAllowDiscrete
		}
	}

	return strings.Join(texts, ", ")
}

// easingsDeclared is a list of timing functions as a declaration says it.
func easingsDeclared(easings []computed.Easing) string {
	texts := make([]string, len(easings))
	for i, easing := range easings {
		texts[i] = easingText(easing)
	}

	return strings.Join(texts, ", ")
}

// easingText is e in CSS, its steps() without the position where it jumps at
// the end, the default.
func easingText(e computed.Easing) string {
	switch e.Kind {
	case computed.Linear:
		return kwLinear
	case computed.EaseIn:
		return kwEaseIn
	case computed.EaseOut:
		return kwEaseOut
	case computed.EaseInOut:
		return kwEaseInOut
	case computed.CubicBezier:
		numbers := make([]string, len(e.Curve))
		for i, number := range e.Curve {
			numbers[i] = exactNumber(number)
		}

		return fnCubicBezier + "(" + strings.Join(numbers, ", ") + ")"
	case computed.Stepped:
		return stepsText(e)
	case computed.Ease:
	}

	return kwEase
}

func stepsText(e computed.Easing) string {
	count := strconv.Itoa(e.Steps)
	switch e.Jump {
	case computed.StartWord:
		return fnSteps + "(" + count + ", " + kwStart + ")"
	case computed.JumpStart:
		return fnSteps + "(" + count + ", " + kwJumpStart + ")"
	case computed.JumpNone:
		return fnSteps + "(" + count + ", " + kwJumpNone + ")"
	case computed.JumpBoth:
		return fnSteps + "(" + count + ", " + kwJumpBoth + ")"
	case computed.JumpEnd:
	}

	return fnSteps + "(" + count + ")"
}
