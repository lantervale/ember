//ember:token-free
package css

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// The text getComputedStyle gives the times and the timing functions of transitions
// and animations.
var (
	_ = writes(computed.PropTransitionDuration, ofTransitions(func(s *computed.TransitionLists) string {
		return durationsText(s.Durations)
	}), always)
	_ = writes(computed.PropTransitionDelay, ofTransitions(func(s *computed.TransitionLists) string {
		return delaysText(s.Delays)
	}), always)
	_ = writes(computed.PropTransitionTiming, ofTransitions(func(s *computed.TransitionLists) string {
		return easingsDeclared(s.Easings)
	}), always)
	_ = writes(computed.PropAnimationDuration, ofAnimations(func(s *computed.AnimationLists) string {
		return durationsText(s.Durations)
	}), always)
	_ = writes(computed.PropAnimationDelay, ofAnimations(func(s *computed.AnimationLists) string {
		return delaysText(s.Delays)
	}), always)
	_ = writes(computed.PropAnimationTiming, ofAnimations(func(s *computed.AnimationLists) string {
		return easingsDeclared(s.Easings)
	}), always)
)

// ofTransitions writes a style from its transitions' lists, "" with none.
func ofTransitions(write func(*computed.TransitionLists) string) func(*computed.Computed) string {
	return func(s *computed.Computed) string {
		if s.TransitionLists == nil {
			return ""
		}

		return write(s.TransitionLists)
	}
}

// ofAnimations writes a style from its animations' lists, "" with none.
func ofAnimations(write func(*computed.AnimationLists) string) func(*computed.Computed) string {
	return func(s *computed.Computed) string {
		if s.AnimationLists == nil {
			return ""
		}

		return write(s.AnimationLists)
	}
}

// durationsText is delaysText for times that go no lower than 0.
func durationsText(seconds []float32) string {
	held := make([]float32, len(seconds))
	for i, time := range seconds {
		held[i] = max(time, 0)
	}

	return delaysText(held)
}

func delaysText(seconds []float32) string {
	texts := make([]string, len(seconds))
	for i, time := range seconds {
		texts[i] = timeText(float64(time))
	}

	return strings.Join(texts, ", ")
}

// timeText is a time in seconds: 0 for NaN, the largest number for an infinite one.
func timeText(seconds float64) string {
	if math.IsNaN(seconds) || seconds == 0 {
		return "0s"
	}
	held := min(max(seconds, -math.MaxFloat64), math.MaxFloat64)

	return strconv.FormatFloat(held, 'g', 6, 64) + "s"
}
