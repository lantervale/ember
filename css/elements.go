package css

import "github.com/lantervale/ember/ui"

// ScriptKeyframe is a keyframe of an animation a program runs on an element, its
// values as text.
type ScriptKeyframe = ui.Keyframe

// Style gives an element the declarations of text, as its style attribute.
func Style(text string) ui.Arg {
	return ui.Style(text)
}

// SetStyle changes the style attribute of n.
func SetStyle(n *ui.Node, text string) {
	n.SetStyle(text)
}

// Animate runs frames on n with timing, as element.animate() does.
func Animate(d *ui.Document, n *ui.Node, frames []ScriptKeyframe, timing ui.Timing) *ui.ScriptAnimation {
	return d.Animate(n, frames, timing)
}
