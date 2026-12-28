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

// A size container has style containment: a counter-increment inside it makes a
// counter of the container's own, and what stands outside reads none of it (CSS
// Containment, css-conditional-5). So a counter shown beside the container cannot size
// the container through the flex layout, the circle the WPT counters-flex-circular
// draws: the item beside it shows 0, one glyph, whatever the container's query says.
func TestACounterIncrementedInASizeContainerStaysInsideIt(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 0; }
#flex { width: 200px; display: flex; flex-direction: row; counter-reset: my-count 0; }
#item1 { flex-grow: 1; height: 100px; }
#container { container-type: size; }
#item2 { flex-grow: 0; font: 50px/1 monospace; }
#item2::before { display: inline-block; content: counter(my-count); }
#ref { font: 50px/1 monospace; width: max-content; background-color: green; }
@container (min-width: 125px) { #inner { counter-increment: my-count 10; background-color: green; } }
`))
	inner := html.Div(ui.ID("inner"))
	container := html.Div(ui.ID("container"), inner)
	item1 := html.Div(ui.ID("item1"), container)
	item2 := html.Div(ui.ID("item2"))
	ref := html.Div(ui.ID("ref"), ui.Text("0"))
	d.Body().Append(html.Div(ui.ID("flex"), item1, item2), ref)

	for range 3 {
		d.Layout(geom.V2(800, 600))
	}

	_, shown, _ := ui.Generated(d, item2, false)
	assert.Equal(t, "0", shown, "the increment inside the container stays inside it")
	assert.Equal(t, d.BorderBox(ref).W, d.BorderBox(item2).W, "one glyph wide")
	assert.Equal(t, float32(200), d.BorderBox(item1).W+d.BorderBox(item2).W)
	assert.Equal(t, d.BorderBox(item1).W, d.BorderBox(container).W)
	green, _ := css.ComputedValue(d, ref, "background-color")
	background, _ := css.ComputedValue(d, inner, "background-color")
	assert.Equal(t, green, background, "the container is wider than 125px, so its query holds")
	assert.Empty(t, d.Warnings())
}

// contain: style scopes counter-increment and counter-set to the element's subtree, the
// element's own reaching outside: what is after the element reads the counter as the
// element itself left it; a counter() inside the element still reads a counter made
// outside, as only the increments are scoped. An element of display: contents makes no
// box and contains nothing.
func TestStyleContainmentScopesTheCountersASubtreeIncrementsOrSets(t *testing.T) {
	d := usual.Document(css.CSS(`
body { counter-reset: n 1 chapter 7; }
.box { contain: style; }
.up { counter-increment: n; }
.set { counter-set: n 40; }
.shows::after { content: counter(n) "/" counter(chapter); }
.contents { display: contents; }
`))
	inside := html.Div(ui.Class("up", "shows"))
	set := html.Div(ui.Class("set", "shows"))
	box := html.Div(ui.Class("box", "up"), inside, set)
	after := html.Div(ui.Class("shows"))
	plain := html.Div(ui.Class("up"), html.Div(ui.Class("up", "shows")))
	afterPlain := html.Div(ui.Class("shows"))
	inContents := html.Div(ui.Class("up", "shows"))
	contents := html.Div(ui.Class("box", "contents", "up"), inContents)
	afterContents := html.Div(ui.Class("shows"))
	d.Body().Append(box, after, plain, afterPlain, contents, afterContents)

	d.Layout(geom.V2(300, 300))

	_, insideText, _ := ui.Generated(d, inside, true)
	_, setText, _ := ui.Generated(d, set, true)
	_, afterText, _ := ui.Generated(d, after, true)
	_, afterPlainText, _ := ui.Generated(d, afterPlain, true)
	_, inContentsText, _ := ui.Generated(d, inContents, true)
	_, afterContentsText, _ := ui.Generated(d, afterContents, true)
	assert.Equal(t, "1/7", insideText,
		"the child's increment makes a counter of its own from 0; chapter is read from outside")
	assert.Equal(t, "40/7", setText, "the set works on that counter")
	assert.Equal(t, "2/7", afterText, "after the box, the body's counter holds the box's own increment alone")
	assert.Equal(t, "4/7", afterPlainText, "without containment two increments reach the body's counter")
	assert.Equal(t, "6/7", inContentsText, "a display: contents element contains nothing")
	assert.Equal(t, "6/7", afterContentsText)
	assert.Empty(t, d.Warnings())
}
