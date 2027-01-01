package ui

import (
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/style"
)

// ScriptAnimation is an animation a program runs on an element, after its
// CSS animations, or one of those that it took (TakeAnimation). Its time is
// the program's: it shows the moment Seek puts it at, and nothing else moves
// it.
type ScriptAnimation struct {
	run *cascade.Scripted
}

// Animate runs frames on n with timing, as element.animate() does, the
// keyframes and the timing typed (style.Frame, style.Timing). It has no
// effect until its Seek; the next frame, or ComputedValue at once, shows
// it.
func (d *Document) Animate(n *Node, frames []style.Keyframe, timing style.Timing) *ScriptAnimation {
	run := d.trans.Animate(n, frames, timing)

	return &ScriptAnimation{run: run}
}

// Seek puts the animation at local seconds into its timing, its delay
// included; with on false it has no effect, as an idle animation, and stays
// where it was.
func (a *ScriptAnimation) Seek(local float64, on bool) {
	a.run.Seek(local, on)
}

// Remove takes the animation off its element, with its effect.
func (a *ScriptAnimation) Remove() {
	a.run.Remove()
}

// RunningTransition is a transition of an element's longhand as scripts
// list it: its times in seconds.
type RunningTransition struct {
	Property string
	Elapsed  float32
	Delay    float32
	Duration float32
}

// TransitionsOf are n's transitions not yet over, by their longhand's
// name, as getAnimations() lists them.
func (d *Document) TransitionsOf(n *Node) []RunningTransition {
	running := d.trans.TransitionsOf(n)

	out := make([]RunningTransition, 0, len(running))
	for _, r := range running {
		out = append(out, RunningTransition{
			Property: r.Property,
			Elapsed:  r.Elapsed,
			Delay:    r.Delay,
			Duration: r.Duration,
		})
	}

	return out
}

// SeekTransition puts n's transition of property at elapsed seconds from
// its making, as a script setting its currentTime; false when none runs.
func (d *Document) SeekTransition(n *Node, property string, elapsed float32) bool {
	return d.trans.SeekTransition(n, property, elapsed)
}

// RunningAnimation is an animation of @keyframes that an element's style gives
// it, as scripts list it: its times in seconds, Elapsed with its delay.
type RunningAnimation struct {
	Name       string
	Elapsed    float32
	Delay      float32
	Duration   float32
	Iterations float32
	Direction  style.AnimationDirection
	Fill       style.AnimationFill
	Paused     bool
}

// AnimationsOf are the animations of @keyframes that n's style gives it, in
// the order of its animation-name, as getAnimations() lists them. One that is
// over stays until its name leaves the style, or a program that took it
// removes it. They are those of the style last worked out: that of a style just
// changed is once a frame has run or a value was asked (css.ComputedValue).
func (d *Document) AnimationsOf(n *Node) []RunningAnimation {
	running := d.trans.AnimationsOf(n)

	out := make([]RunningAnimation, 0, len(running))
	for _, r := range running {
		out = append(out, RunningAnimation{
			Name:       r.Name,
			Elapsed:    r.Elapsed,
			Delay:      r.Delay,
			Duration:   r.Duration,
			Iterations: r.Iterations,
			Direction:  r.Direction,
			Fill:       r.Fill,
			Paused:     r.Paused,
		})
	}

	return out
}

// TakeAnimation hands the time of the i-th of n's AnimationsOf to the program:
// from then on only Seek moves it, whatever animation-play-state says. The rest
// of its timing stays its style's. It is nil where n has no such animation.
func (d *Document) TakeAnimation(n *Node, i int) *ScriptAnimation {
	run := d.trans.Take(n, i)
	if run == nil {
		return nil
	}

	return &ScriptAnimation{run: run}
}
