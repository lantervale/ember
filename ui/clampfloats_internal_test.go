package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/platform"
)

const clampedFloats = `
@keyframes fade {
	from { opacity: 0.9; }
	to { opacity: 0.4; }
}
.page {
	height: 180px;
	overflow: auto;
}
.clamp {
	line-clamp: 2;
	width: 90px;
	margin-top: 30px;
	line-height: 20px;
}
.fading {
	animation: fade 2s linear infinite;
}
.fading a:hover {
	color: green;
}
.clipped {
	overflow: hidden;
	width: 4px;
	height: 1px;
}
.clipped div {
	width: 9px;
	height: 9px;
	background-color: green;
}
.float {
	float: left;
	width: 20px;
	height: 90px;
	background-color: red;
}
.long {
	height: 600px;
}
`

// A block that fades is drawn again alone, from what an earlier paint kept of it: where its
// clamp ends its floats too.
func TestAClampStillCutsAFloatOfABlockDrawnAgainAlone(t *testing.T) {
	checked(t)
	clipped := func() *Node { return Div(Class("clipped"), Div()) }
	link := A(Attr("href", "#"), Text("link"))
	fading := Div(
		Class("fading"),
		// their clips take the room of those the earlier paint made
		clipped(),
		clipped(),
		clipped(),
		clipped(),
		Div(Class("float")),
		link,
		Text(" one two three four five six seven"),
	)
	page := Div(
		Class("page"),
		Div(Class("clamp"), fading),
		Div(Class("long")),
	)
	doc := usualDocument(sheetText(clampedFloats))
	doc.Body().Append(page)
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	away := geom.V2(280, 190)
	hover := func(at geom.Vec2, on bool) {
		win.Input().SetMouse(at)
		w.RunFrames(4)
		assert.Equal(t, on, dom.StateOf(link).Has(dom.Hover))
	}
	hover(away, false)
	round := replaysRound(w)
	w.RunFrames(4)
	assert.Equal(t, 4, replaysRound(w)-round, "drawn again alone")

	hover(link.Box().Center(), true)
	hover(away, false)
	doc.SetScroll(page, geom.V2(0, 20))
	hover(link.Box().Center(), true)
	hover(away, false)
}
