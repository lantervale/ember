package css

import (
	"strings"

	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
)

// ScriptKeyframe is a keyframe of an animation a program runs on an element, its
// values as text; ui's own is the typed style.Keyframe.
type ScriptKeyframe = css.ScriptKeyframe

// ScriptTiming is how a program's animation runs, its values as text; ui's own
// is the typed style.Timing.
type ScriptTiming = css.ScriptTiming

// Style gives an element the declarations of text, as its style attribute, after any
// an earlier argument gave, so a property set twice takes the later value.
func Style(text string) ui.Arg {
	return styleText(text)
}

// styleText is an argument that adds itself to the style attribute.
type styleText string

func (s styleText) Apply(n *ui.Node) {
	text := string(s)
	before := strings.TrimRight(strings.TrimSpace(n.Style()), ";")
	if before != "" {
		text = before + "; " + text
	}
	n.SetAttr("style", text)
}

// SetStyle changes the style attribute of n.
func SetStyle(n *ui.Node, text string) {
	n.SetAttr("style", text)
}

// Animate runs frames on n with timing, as element.animate() does, read from
// their text.
func Animate(d *ui.Document, n *ui.Node, frames []ScriptKeyframe, timing ScriptTiming) *ui.ScriptAnimation {
	return d.Animate(n, css.TypedKeyframes(frames), css.TypedTiming(timing))
}
