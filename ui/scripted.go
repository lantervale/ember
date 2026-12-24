package ui

import (
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/style"
)

// ScriptAnimation is an animation a program runs on an element, after its
// CSS animations. Its time is the program's: it shows the moment Seek
// puts it at, and nothing else moves it.
type ScriptAnimation = cascade.Scripted

// Animate runs frames on n with timing, as element.animate() does, the
// keyframes and the timing typed (style.Frame, style.Timing). It has no
// effect until its Seek; the next frame, or ComputedValue at once, shows
// it.
func (d *Document) Animate(n *Node, frames []style.Keyframe, timing style.Timing) *ScriptAnimation {
	return d.trans.Animate(n, frames, timing)
}

// RunningTransition is a transition of an element's longhand as scripts
// list it: its times in seconds.
type RunningTransition = cascade.RunningTransition

// TransitionsOf are n's transitions not yet over, by their longhand's
// name, as getAnimations() lists them.
func (d *Document) TransitionsOf(n *Node) []RunningTransition {
	return d.trans.TransitionsOf(n)
}

// SeekTransition puts n's transition of property at elapsed seconds from
// its making, as a script setting its currentTime; false when none runs.
func (d *Document) SeekTransition(n *Node, property string, elapsed float32) bool {
	return d.trans.SeekTransition(n, property, elapsed)
}
