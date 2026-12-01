package ui

import "github.com/lantervale/ember/ui/css"

// Keyframe is a keyframe of an animation a program runs on an element,
// as Web Animations' element.animate() takes it.
type Keyframe = css.ScriptKeyframe

// Timing is how a program's animation runs: its duration, delay,
// iterations, direction, fill, easing and composite.
type Timing = css.ScriptTiming

// ScriptAnimation is an animation a program runs on an element, after its
// CSS animations. Its time is the program's: it shows the moment Seek
// puts it at, and nothing else moves it.
type ScriptAnimation = css.Scripted

// Animate runs frames on n with timing, as element.animate() does. It has
// no effect until its Seek; the next frame, or ComputedValue at once,
// shows it.
func (d *Document) Animate(n *Node, frames []Keyframe, timing Timing) *ScriptAnimation {
	return d.trans.Animate(n, frames, timing)
}
