//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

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
	case computed.JumpStart:
		return fnSteps + "(" + count + ", " + kwStart + ")"
	case computed.JumpNone:
		return fnSteps + "(" + count + ", " + kwJumpNone + ")"
	case computed.JumpBoth:
		return fnSteps + "(" + count + ", " + kwJumpBoth + ")"
	case computed.JumpEnd:
	}

	return fnSteps + "(" + count + ")"
}
