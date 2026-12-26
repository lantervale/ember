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
	assert.Equal(t, ref.Box().W, item2.Box().W, "one glyph wide")
	assert.Equal(t, float32(200), item1.Box().W+item2.Box().W)
	assert.Equal(t, item1.Box().W, container.Box().W)
	green, _ := css.ComputedValue(d, ref, "background-color")
	background, _ := css.ComputedValue(d, inner, "background-color")
	assert.Equal(t, green, background, "the container is wider than 125px, so its query holds")
	assert.Empty(t, d.Warnings())
}

// contain: style scopes counter-increment and counter-set to the element's subtree:
// what is after the element reads the counter as it was before it; a counter() inside the
// element still reads a counter made outside, as only the increments are scoped.
func TestStyleContainmentScopesTheCountersASubtreeIncrementsOrSets(t *testing.T) {
	d := usual.Document(css.CSS(`
body { counter-reset: n 1 chapter 7; }
.box { contain: style; }
.up { counter-increment: n; }
.set { counter-set: n 40; }
.shows::after { content: counter(n) "/" counter(chapter); }
`))
	inside := html.Div(ui.Class("up", "shows"))
	set := html.Div(ui.Class("set", "shows"))
	box := html.Div(ui.Class("box", "up"), inside, set)
	after := html.Div(ui.Class("shows"))
	plain := html.Div(ui.Class("up"), html.Div(ui.Class("up", "shows")))
	afterPlain := html.Div(ui.Class("shows"))
	d.Body().Append(box, after, plain, afterPlain)

	d.Layout(geom.V2(300, 300))

	_, insideText, _ := ui.Generated(d, inside, true)
	_, setText, _ := ui.Generated(d, set, true)
	_, afterText, _ := ui.Generated(d, after, true)
	_, afterPlainText, _ := ui.Generated(d, afterPlain, true)
	assert.Equal(t, "2/7", insideText,
		"the box's own increment makes a counter from 0 and its child adds one; chapter is read from outside")
	assert.Equal(t, "40/7", setText, "the set works on the box's own counter")
	assert.Equal(t, "1/7", afterText, "after the box, the body's counter stands as before it")
	assert.Equal(t, "3/7", afterPlainText, "without containment two increments reach the body's counter")
	assert.Empty(t, d.Warnings())
}
