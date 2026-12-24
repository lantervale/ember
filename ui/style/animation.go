package style

import "github.com/lantervale/ember/internal/computed"

// Easing is how a progress runs from 0 to 1: a named curve, a cubic Bézier
// (Bezier) or steps (Steps). Its zero value is Ease.
type Easing = computed.Easing

// EasingKind is the kind of an Easing.
type EasingKind = computed.EasingKind

// The named easings, and the kinds of the made ones.
const (
	Ease        = computed.Ease
	Linear      = computed.Linear
	EaseIn      = computed.EaseIn
	EaseOut     = computed.EaseOut
	EaseInOut   = computed.EaseInOut
	CubicBezier = computed.CubicBezier
	Stepped     = computed.Stepped
)

// Bezier is the easing of the cubic Bézier curve whose control points are
// (x1, y1) and (x2, y2), as cubic-bezier() writes it.
func Bezier(x1, y1, x2, y2 float64) Easing {
	return Easing{Kind: CubicBezier, Curve: [4]float64{x1, y1, x2, y2}}
}

// StepJump is where a stepped easing jumps: at the end of each step, at
// its start, at neither end or at both.
type StepJump = computed.StepJump

// Where a stepped easing jumps.
const (
	JumpEnd   = computed.JumpEnd
	JumpStart = computed.JumpStart
	JumpNone  = computed.JumpNone
	JumpBoth  = computed.JumpBoth
)

// Steps is the easing of count equal steps, jumping at jump, as steps()
// writes it.
func Steps(count int, jump StepJump) Easing {
	return Easing{Kind: Stepped, Steps: count, Jump: jump}
}

// Composite is how an animation's values combine with what is under them.
type Composite = computed.Composite

// The ways an animation's values combine with what is under them.
const (
	ComposeReplace    = computed.ComposeReplace
	ComposeAdd        = computed.ComposeAdd
	ComposeAccumulate = computed.ComposeAccumulate
)

// AnimationDirection is the way an animation's iterations run.
type AnimationDirection = computed.AnimationDirection

// The ways an animation's iterations run.
const (
	AnimateNormal           = computed.AnimateNormal
	AnimateReverse          = computed.AnimateReverse
	AnimateAlternate        = computed.AnimateAlternate
	AnimateAlternateReverse = computed.AnimateAlternateReverse
)

// AnimationFill is what an animation's element shows before its first
// iteration and after its last.
type AnimationFill = computed.AnimationFill

// What an animation's element shows outside its iterations.
const (
	FillNone      = computed.FillNone
	FillForwards  = computed.FillForwards
	FillBackwards = computed.FillBackwards
	FillBoth      = computed.FillBoth
)

// Keyframe is a keyframe of an animation a program runs on an element, as
// Web Animations' element.animate() takes it: its offset from 0 to 1 and
// its declarations, with the easing of the interval it begins and how its
// values combine with what is under them where it says so (Eased,
// Composed), the animation's own otherwise.
type Keyframe struct {
	Offset       float32
	Declarations []Declaration
	easing       Easing
	eased        bool
	composite    Composite
	composed     bool
}

// Frame is the keyframe of declarations at the offset, from 0 to 1.
func Frame(offset float32, declarations ...Declaration) Keyframe {
	return Keyframe{Offset: offset, Declarations: declarations}
}

// Eased is the keyframe with the easing of the interval it begins.
func (k Keyframe) Eased(easing Easing) Keyframe {
	k.easing = easing
	k.eased = true

	return k
}

// Composed is the keyframe with the way its values combine with what is
// under them.
func (k Keyframe) Composed(composite Composite) Keyframe {
	k.composite = composite
	k.composed = true

	return k
}

// Easing is the easing of the interval the keyframe begins, false for the
// animation's own.
func (k Keyframe) Easing() (Easing, bool) {
	return k.easing, k.eased
}

// Composite is how the keyframe's values combine with what is under them,
// false for the animation's own.
func (k Keyframe) Composite() (Composite, bool) {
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
	Direction       AnimationDirection
	Fill            AnimationFill
	// Easing is Ease by itself, where element.animate() starts from
	// linear: a program that wants linear says so.
	Easing    Easing
	Composite Composite
}
