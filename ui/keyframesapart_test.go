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
			assert.InDelta(t, c.was, doc.BorderBox(box).W, 0.01)

			if c.change != nil {
				c.change(parent, box)
			}
			doc.Layout(c.to)

			assert.InDelta(t, c.then, doc.BorderBox(box).W, 0.01)
		})
	}
}

// A keyframe that inherits takes what the parent's animation gives it at that moment, from
// the first layout on, through every element between. The answers are Chrome 158's.
func TestKeyframesInheritWhatTheParentAnimates(t *testing.T) {
	const sheet = `
@keyframes moves {
	from {
		margin-left: 0px;
	}

	to {
		margin-left: 40px;
	}
}

@keyframes follows {
	from {
		margin-left: 0px;
	}

	to {
		margin-left: inherit;
	}
}

.moving {
	animation: moves 1s linear -0.5s paused;
}

.following {
	animation: follows 1s linear -0.5s paused;
}
`
	page := func(classes ...string) (*ui.Document, *ui.Node, []*ui.Node) {
		doc := usual.Document(css.CSS(sheet))
		inner, outer := html.Div(ui.Class("following")), html.Div(ui.Class("following"))
		outer.Append(inner)
		parent := html.Div(ui.Class(classes...), outer)
		doc.Body().Append(parent)
		doc.Layout(geom.V2(400, 300))

		return doc, parent, []*ui.Node{outer, inner}
	}
	margins := func(doc *ui.Document, nodes []*ui.Node) []string {
		read := make([]string, len(nodes))
		for i, n := range nodes {
			read[i], _ = css.ComputedValue(doc, n, "margin-left")
		}

		return read
	}

	doc, _, following := page("moving")
	assert.Equal(t, []string{"10px", "5px"}, margins(doc, following), "from the start")

	doc, parent, following := page()
	assert.Equal(t, []string{"0px", "0px"}, margins(doc, following), "a parent that is still")
	parent.AddClass("moving")
	doc.Layout(geom.V2(400, 300))
	assert.Equal(t, []string{"10px", "5px"}, margins(doc, following), "once it moves")
}

// Keyframes in a unit of the window follow it though another element's keyframes read the
// medium, which styles the whole page again.
func TestKeyframesInWindowUnitsFollowBesideAMediaQuery(t *testing.T) {
	doc := usual.Document(css.CSS(`
@keyframes window {
	from {
		margin-left: 0px;
	}

	to {
		margin-left: 10vw;
	}
}

@keyframes medium {
	to {
		margin-left: if(media(min-width: 500px): 70px; else: 30px);
	}
}

i {
	display: block;
	animation: window 1s linear -0.5s paused;
}

b {
	animation: medium 1s linear -0.5s paused;
}
`))
	moving := html.I()
	doc.Body().Append(moving, html.B())

	for width, want := range map[float32]string{400: "20px", 300: "15px", 700: "35px", 800: "40px"} {
		doc.Layout(geom.V2(width, 300))
		margin, _ := css.ComputedValue(doc, moving, "margin-left")

		assert.Equal(t, want, margin, "%v wide", width)
	}
}
