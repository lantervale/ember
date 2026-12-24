package rules

import "github.com/lantervale/ember/internal/computed"

// ProgramKeyframe is a keyframe of an animation a program runs on an element,
// as Web Animations' element.animate() takes it: its offset from 0 to 1 and
// its declarations, with the easing of the interval it begins and how its
// values combine with what is under them where it says so (Eased,
// Composed), the animation's own otherwise.
type ProgramKeyframe struct {
	Offset       float32
	Declarations []Declaration
	easing       computed.Easing
	eased        bool
	composite    computed.Composite
	composed     bool
}

// Eased is the keyframe with the easing of the interval it begins.
func (k ProgramKeyframe) Eased(easing computed.Easing) ProgramKeyframe {
	k.easing = easing
	k.eased = true

	return k
}

// Composed is the keyframe with the way its values combine with what is
// under them.
func (k ProgramKeyframe) Composed(composite computed.Composite) ProgramKeyframe {
	k.composite = composite
	k.composed = true

	return k
}

// Easing is the easing of the interval the keyframe begins, false for the
// animation's own.
func (k ProgramKeyframe) Easing() (computed.Easing, bool) {
	return k.easing, k.eased
}

// Composite is how the keyframe's values combine with what is under them,
// false for the animation's own.
func (k ProgramKeyframe) Composite() (computed.Composite, bool) {
	return k.composite, k.composed
}

// Timing is how a program's animation runs, as Web Animations' timing:
// times in seconds, the iterations the program sets (none by itself,
// which runs nothing whatever the duration; +Inf for ever), the
// direction of its iterations, what its element shows outside them, the
// easing its whole iteration's progress goes through and how its
// keyframes combine by default.
type Timing struct {
	Duration, Delay float32
	Iterations      float32
	Direction       computed.AnimationDirection
	Fill            computed.AnimationFill
	// Easing is Ease by itself, where element.animate() starts from
	// linear: a program that wants linear says so.
	Easing    computed.Easing
	Composite computed.Composite
}
