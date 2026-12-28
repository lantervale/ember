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

	hover(doc.BorderBox(link).Center(), true)
	hover(away, false)
	doc.SetScroll(page, geom.V2(0, 20))
	hover(doc.BorderBox(link).Center(), true)
	hover(away, false)
}

// A float in a stacking context of a clamped box, which a hover draws again alone after a
// scroll, is cut where the box is now.
func TestAClampsCutMovesWithAContextDrawnAgain(t *testing.T) {
	checked(t)
	doc := usualDocument(ScrollingViewport(), sheetText(`
body {
	margin: 0;
}
p {
	margin: 0;
	height: 60px;
}
.clamp {
	line-clamp: 2;
	width: 120px;
}
.context {
	position: relative;
	z-index: 0;
}
.float {
	float: left;
	width: 30px;
	height: 150px;
	background-color: red;
}
a:hover {
	color: green;
}
`))
	link := A(Text("a link"))
	words := Text("some words that take more than two lines when it is narrow and go on")
	context := Div(
		Class("context"),
		Div(Class("float"), link),
		words,
	)
	doc.Body().Append(
		P(Text("before")),
		P(Text("before")),
		Div(Class("clamp"), context),
	)
	for range 20 {
		doc.Body().Append(P(Text("after")))
	}
	win := platform.NewWindow(platform.Size(300, 260))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 250))
	w.RunFrames(3)

	ScrollTo(doc, doc.HTML(), geom.V2(0, 60))
	w.RunFrames(2)
	hoverOver(win, link)
	w.RunFrames(2)
}
