package css

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
)

// ScriptKeyframe is a keyframe of an animation a program runs on an element, its
// values as text; ui's own is the typed style.Keyframe.
type ScriptKeyframe = css.ScriptKeyframe

// ScriptTiming is how a program's animation runs, its values as text; ui's own
// is the typed style.Timing.
type ScriptTiming = css.ScriptTiming

// Style gives an element the declarations of text, as its style attribute.
func Style(text string) ui.Arg {
	return ui.Style(text)
}

// SetStyle changes the style attribute of n.
func SetStyle(n *ui.Node, text string) {
	n.SetStyle(text)
}

// Animate runs frames on n with timing, as element.animate() does, read from
// their text.
func Animate(d *ui.Document, n *ui.Node, frames []ScriptKeyframe, timing ScriptTiming) *ui.ScriptAnimation {
	return d.Animate(n, css.TypedKeyframes(frames), css.TypedTiming(timing))
}
