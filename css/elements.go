//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/ui"
)

// Style gives an element the declarations of text, as its style attribute, after any
// an earlier argument gave, so a property set twice takes the later value.
func Style(text string) ui.Arg {
	return styleText(text)
}

// styleText is an argument that adds itself to the style attribute.
type styleText string

func (s styleText) Apply(n *ui.Node) {
	text := string(s)
	before, _ := n.Attr("style")
	before = strings.TrimRight(strings.TrimSpace(before), ";")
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
	return d.Animate(n, TypedKeyframes(frames), TypedTiming(timing))
}
