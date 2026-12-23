//ember:token-free
package css

import (
	"slices"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

// ScriptKeyframe is a keyframe of an animation a script gives an element,
// as Web Animations' element.animate() takes it: its offset from 0 to 1,
// the easing of the interval it begins and how its values combine with
// what is under them ("" for the animation's own), and its declarations
// as a style attribute writes them.
type ScriptKeyframe struct {
	Offset       float32
	Easing       string
	Composite    string
	Declarations string
}

// ScriptTiming is how a script's animation runs, as Web Animations'
// timing: times in seconds, Iterations possibly infinite, Direction and
// Fill as animation-direction and animation-fill-mode write them, Easing
// what the whole iteration's progress goes through, Composite how its
// keyframes combine by default.
type ScriptTiming struct {
	Duration, Delay float32
	Iterations      float32
	Direction, Fill string
	Easing          string
	Composite       string
}

// Scripted is an animation a script runs on an element. Its time is the
// script's to set: nothing moves it but Seek.
type Scripted struct {
	t  *Transitions
	n  *dom.Node
	an *animation
}

// Animate runs frames on n with timing, after n's CSS animations and the
// script animations it already runs. It has no effect until Seek.
func (t *Transitions) Animate(n *dom.Node, frames []ScriptKeyframe, timing ScriptTiming) *Scripted {
	t.touch()
	run := rules.NewKeyframes("", scriptFrames(frames))
	an := &animation{
		Animation: computed.Animation{
			Duration:   timing.Duration,
			Delay:      timing.Delay,
			Easing:     computed.Easing{Kind: computed.Linear},
			Iterations: timing.Iterations,
			Direction:  playDirection(timing.Direction),
			Fill:       fillOf(timing.Fill),
			Paused:     true,
			Composite:  compositeNamed(timing.Composite),
		},
		frames:   &run,
		effect:   easingOf(timing.Easing).Func(),
		scripted: true,
		off:      true,
	}

	a := t.anims[n]
	if a == nil {
		a = &nodeAnims{}
		t.anims[n] = a
	}
	a.scripted = append(a.scripted, an)
	a.restyled = true
	restyle(n)

	return &Scripted{t: t, n: n, an: an}
}

// Seek puts the animation at local seconds into its timing, its delay
// included; with on false it has no effect, as an idle animation.
func (s *Scripted) Seek(local float64, on bool) {
	s.t.touch()
	if s.an.elapsed == float32(local) && s.an.off == !on {
		return
	}
	s.an.elapsed = float32(local)
	s.an.off = !on
	restyle(s.n)
}

// Remove takes the animation off its element, with its effect.
func (s *Scripted) Remove() {
	s.t.touch()
	a := s.t.anims[s.n]
	if a == nil {
		return
	}
	a.scripted = slices.DeleteFunc(a.scripted, func(an *animation) bool { return an == s.an })
	a.restyled = true
	restyle(s.n)
}

// scriptFrames are a script's keyframes as an @keyframes rule's, their
// easing and composite as the declarations a keyframe of a rule sets
// them with.
func scriptFrames(given []ScriptKeyframe) []rules.Keyframe {
	frames := make([]rules.Keyframe, 0, len(given))
	for _, g := range given {
		decls, _ := ParseInline(g.Declarations)
		if g.Easing != "" {
			timing, _ := ParseInline("animation-timing-function: " + g.Easing)
			decls = append(decls, timing...)
		}
		if g.Composite != "" {
			composition, _ := ParseInline("animation-composition: " + g.Composite)
			decls = append(decls, composition...)
		}
		frames = append(frames, rules.NewKeyframe(g.Offset, decls))
	}

	return frames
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
	switch name {
	case "add":
		return computed.ComposeAdd
	case "accumulate":
		return computed.ComposeAccumulate
	}
	return computed.ComposeReplace
}
