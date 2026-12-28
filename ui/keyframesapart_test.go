package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// Keyframes follow what they read as it changes, though the element's own style, which
// reads none of it, stays the same.
func TestKeyframesFollowWhatTheyReadAsInChrome(t *testing.T) {
	small, wide := geom.V2(400, 300), geom.V2(800, 300)
	cases := map[string]struct {
		width     string
		change    func(parent, box *ui.Node)
		to        geom.Vec2
		was, then float32
	}{
		"the window's width":  {width: "10vw", to: wide, was: 40, then: 80},
		"the window's height": {width: "10vh", to: geom.V2(400, 500), was: 30, then: 50},
		"a media query":       {width: "if(media(width > 600px): 90px; else: 20px)", to: wide, was: 20, then: 90},
		"an attribute": {
			width:  "attr(data-size px)",
			change: func(_, box *ui.Node) { box.SetAttr("data-size", "12") },
			to:     small,
			was:    7,
			then:   12,
		},
		"an attribute taken off": {
			width:  "attr(data-size px, 33px)",
			change: func(_, box *ui.Node) { box.RemoveAttr("data-size") },
			to:     small,
			was:    7,
			then:   33,
		},
		"what the parent has": {
			width:  "inherit",
			change: func(parent, _ *ui.Node) { parent.AddClass("wide") },
			to:     small,
			was:    100,
			then:   200,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			doc := usual.Document(css.CSS("@keyframes reads { from, to { width: " + c.width + "; } }\n" +
				".box { animation: reads 10s linear; }\n" +
				".parent { width: 100px; }\n.parent.wide { width: 200px; }"))
			box := html.Div(ui.Class("box"))
			box.SetAttr("data-size", "7")
			parent := html.Div(ui.Class("parent"), box)
			doc.Body().Append(parent)
			doc.Layout(small)
			// An animation that has just started is matched once more at the next change.
			parent.AddClass("settled")
			doc.Layout(small)
			assert.InDelta(t, c.was, box.Box().W, 0.01)

			if c.change != nil {
				c.change(parent, box)
			}
			doc.Layout(c.to)

			assert.InDelta(t, c.then, box.Box().W, 0.01)
		})
	}
}
