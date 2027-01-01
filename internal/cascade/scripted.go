package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// Scripted is an animation a script runs on an element, or one of its style
// that a script took. Its time is the script's to set: nothing moves it but
// Seek.
type Scripted struct {
	t  *Transitions
	n  *dom.Node
	an *animation
}

// Animate runs frames on n with timing, after n's CSS animations and the
// script animations it already runs. It has no effect until Seek.
func (t *Transitions) Animate(n *dom.Node, frames []rules.ProgramKeyframe, timing rules.Timing) *Scripted {
	t.touch()
	run := rules.NewKeyframes("", scriptFrames(frames))
	an := &animation{
		Animation: computed.Animation{
			Duration:   timing.Duration,
			Delay:      timing.Delay,
			Easing:     computed.Easing{Kind: computed.Linear},
			Iterations: timing.Iterations,
			Direction:  timing.Direction,
			Fill:       timing.Fill,
			Paused:     true,
			Composite:  timing.Composite,
		},
		frames:   &run,
		effect:   timing.Easing.Func(),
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
// included; with on false it has no effect, as an idle animation, and stays
// where it was.
func (s *Scripted) Seek(local float64, on bool) {
	s.t.touch()
	if !on {
		local = float64(s.an.elapsed)
	}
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
	s.an.off, s.an.removed = true, true
	a.scripted = slices.DeleteFunc(a.scripted, func(an *animation) bool { return an == s.an })
	a.restyled = true
	restyle(s.n)
}

// scriptFrames are a script's keyframes as an @keyframes rule's, their
// own easing and composite as the declarations a keyframe of a rule sets
// them with.
func scriptFrames(given []rules.ProgramKeyframe) []rules.Keyframe {
	frames := make([]rules.Keyframe, 0, len(given))
	for _, g := range given {
		decls := slices.Clone(g.Declarations)
		if easing, eased := g.Easing(); eased {
			decls = append(decls, typedDeclaration(computed.PropAnimationTiming, []computed.Easing{easing}))
		}
		if composite, composed := g.Composite(); composed {
			decls = append(decls, typedDeclaration(computed.PropAnimationComposition, []computed.Composite{composite}))
		}
		frames = append(frames, rules.NewKeyframe(g.Offset, decls))
	}

	return frames
}

// typedDeclaration is the declaration of name read to specified, as the
// language reads one.
func typedDeclaration(name string, specified any) rules.Declaration {
	return rules.NewDeclaration(rules.Parts{Name: name, Specified: specified, Read: true})
}
