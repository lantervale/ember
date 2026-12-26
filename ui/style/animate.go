package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// KeyframeSet is the frames an animation runs through: Keyframes.
type KeyframeSet = rules.KeyframeSet

// Keyframes is the set of frames named name, for an AnimationPart to run and a sheet to
// hold (Stylesheet.WithKeyframes).
//
//go:noinline
func Keyframes(name string, frames ...Keyframe) KeyframeSet {
	return rules.NewKeyframeSet(name, frames)
}

// AnimationPart is one of the animations Animation runs.
type AnimationPart struct {
	// Keyframes is what it runs through: the frames the sheets of the Document hold under
	// the name of this set (Stylesheet.WithKeyframes). The zero value runs nothing.
	Keyframes KeyframeSet
	// Duration is how long an iteration takes, and Delay how long it waits before the
	// first, in seconds. A Delay below 0 starts it part way through.
	Duration, Delay float32
	// Easing is how it runs from each frame to the next, Ease by itself, where the frame
	// does not say (Keyframe.Eased).
	Easing Easing
	// Iterations is how many times it runs, math.Inf(1) for ever and 0 for once.
	Iterations float32
	Direction  AnimationDirection
	// Fill is what the element shows before the first iteration and after the last,
	// nothing of the animation by itself.
	Fill AnimationFill
	// Composite is how its values combine with those under them, where the frame does not
	// say (Keyframe.Composed).
	Composite Composite
	// Paused holds it where it is.
	Paused bool
}

// Animation runs each part from when a rule first gives it to an element, in place of
// the animations of the rules it wins over. With no part it runs nothing.
//
//go:noinline
func Animation(parts ...AnimationPart) Group {
	if len(parts) == 0 {
		parts = []AnimationPart{{}}
	}

	var (
		names      = make([]values.AnimationName, len(parts))
		durations  = make([]float32, len(parts))
		easings    = make([]Easing, len(parts))
		delays     = make([]float32, len(parts))
		iterations = make([]float32, len(parts))
		directions = make([]AnimationDirection, len(parts))
		fills      = make([]AnimationFill, len(parts))
		paused     = make([]bool, len(parts))
		composites = make([]Composite, len(parts))
	)
	for i, part := range parts {
		name := part.Keyframes.Name()
		names[i] = values.AnimationName{Name: name, None: name == ""}
		durations[i] = part.Duration
		easings[i] = part.Easing
		delays[i] = part.Delay
		iterations[i] = part.Iterations
		if part.Iterations == 0 {
			iterations[i] = 1
		}
		directions[i] = part.Direction
		fills[i] = part.Fill
		paused[i] = part.Paused
		composites[i] = part.Composite
	}

	return Group{
		declare[[]values.AnimationName](computed.PropAnimationName, names),
		declare[[]float32](computed.PropAnimationDuration, durations),
		declare[[]Easing](computed.PropAnimationTiming, easings),
		declare[[]float32](computed.PropAnimationDelay, delays),
		declare[[]float32](computed.PropAnimationCount, iterations),
		declare[[]AnimationDirection](computed.PropAnimationDir, directions),
		declare[[]AnimationFill](computed.PropAnimationFill, fills),
		declare[[]bool](computed.PropAnimationPlay, paused),
		declare[[]Composite](computed.PropAnimationComposition, composites),
	}
}
