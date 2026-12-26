//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

// ScriptKeyframe is a keyframe of an animation a script gives an element,
// as Web Animations' element.animate() takes it in text: its offset from 0
// to 1, the easing of the interval it begins and how its values combine
// with what is under them ("" for the animation's own), and its
// declarations as a style attribute writes them. TypedKeyframes reads it.
type ScriptKeyframe struct {
	Offset       float32
	Easing       string
	Composite    string
	Declarations string
}

// ScriptTiming is how a script's animation runs, as Web Animations'
// timing in text: times in seconds, Iterations possibly infinite,
// Direction and Fill as animation-direction and animation-fill-mode write
// them, Easing what the whole iteration's progress goes through, Composite
// how its keyframes combine by default. TypedTiming reads it.
type ScriptTiming struct {
	Duration, Delay float32
	Iterations      float32
	Direction, Fill string
	Easing          string
	Composite       string
}

// TypedKeyframes reads a script's keyframes from their text. An easing or
// a composite the text does not read, "" among them, leaves the keyframe
// to the animation's own.
func TypedKeyframes(given []ScriptKeyframe) []rules.ProgramKeyframe {
	frames := make([]rules.ProgramKeyframe, 0, len(given))
	for _, g := range given {
		decls, _ := ParseInline(g.Declarations)
		frame := rules.ProgramKeyframe{Offset: g.Offset, Declarations: decls}
		if easing, ok := readEasingText(g.Easing); ok {
			frame = frame.Eased(easing)
		}
		if composite, ok := readCompositeText(g.Composite); ok {
			frame = frame.Composed(composite)
		}
		frames = append(frames, frame)
	}

	return frames
}

// TypedTiming reads a script's timing from its text.
func TypedTiming(t ScriptTiming) rules.Timing {
	return rules.Timing{
		Duration:   t.Duration,
		Delay:      t.Delay,
		Iterations: t.Iterations,
		Direction:  playDirection(t.Direction),
		Fill:       fillOf(t.Fill),
		Easing:     easingOf(t.Easing),
		Composite:  compositeNamed(t.Composite),
	}
}

func playDirection(name string) computed.AnimationDirection {
	switch name {
	case "reverse":
		return computed.AnimateReverse
	case "alternate":
		return computed.AnimateAlternate
	case "alternate-reverse":
		return computed.AnimateAlternateReverse
	}
	return computed.AnimateNormal
}

func fillOf(name string) computed.AnimationFill {
	switch name {
	case "forwards":
		return computed.FillForwards
	case "backwards":
		return computed.FillBackwards
	case kwBoth:
		return computed.FillBoth
	}
	return computed.FillNone
}

func compositeNamed(name string) computed.Composite {
	composite, _ := readCompositeText(name)

	return composite
}

// readCompositeText reads the animation-composition text writes, false for
// none or one that is not read.
func readCompositeText(text string) (computed.Composite, bool) {
	written := items(componentsOf(text))
	if len(written) != 1 || !isWord(written[0], "replace", "add", "accumulate") {
		return computed.ComposeReplace, false
	}

	return compositeOf(written[0]), true
}
