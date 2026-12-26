package style

import "github.com/lantervale/ember/internal/computed"

// TransitionPart is how Transition moves one property from the value it had to the
// one it is given.
type TransitionPart struct {
	// Property is the CSS name of what moves: a longhand, a shorthand for all of its
	// own, or a variable with its two dashes. "" is all of them but the variables. A
	// sheet drops a transition with a name the engine does not know, with a warning.
	Property string
	// Duration is how long it takes, in seconds.
	Duration float32
	// Easing is how it runs in that time, Ease by itself.
	Easing Easing
}

// Transition moves each part's property when its value changes, in place of the
// transitions of the rules it wins over. With no part it moves nothing.
//
//go:noinline
func Transition(parts ...TransitionPart) Group {
	if len(parts) == 0 {
		parts = []TransitionPart{{Property: computed.WordNone}}
	}

	var (
		properties = make([]string, len(parts))
		durations  = make([]float32, len(parts))
		easings    = make([]Easing, len(parts))
		delays     = make([]float32, len(parts))
		discrete   = make([]bool, len(parts))
	)
	for i, part := range parts {
		properties[i] = part.Property
		if part.Property == "" {
			properties[i] = computed.WordAll
		}
		durations[i] = part.Duration
		easings[i] = part.Easing
	}

	return Group{
		declare[[]string](computed.PropTransitionProperty, properties),
		declare[[]float32](computed.PropTransitionDuration, durations),
		declare[[]Easing](computed.PropTransitionTiming, easings),
		declare[[]float32](computed.PropTransitionDelay, delays),
		declare[[]bool](computed.PropTransitionBehavior, discrete),
	}
}
