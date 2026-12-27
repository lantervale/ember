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

// viewportUnitsSheet has a mark as large as the viewport, out of the flow so that it
// changes no other box.
const viewportUnitsSheet = `
body {
  margin: 0;
}
.mark {
  position: absolute;
  width: 100vw;
  height: 100vh;
}
.contained {
  position: absolute;
  width: 100cqw;
  height: 100cqh;
}
.scrolls {
  overflow: scroll;
}
`

// viewportUnits is how large 100vw by 100vh is in a page 200 by 100, under rules.
func viewportUnits(rules string, opts ...ui.DocumentOption) geom.Vec2 {
	opts = append(opts, ui.ScrollingViewport(), css.CSS(viewportUnitsSheet), css.CSS(rules))
	d := usual.Document(opts...)
	mark := html.Div(ui.Class("mark"))
	d.Body().Append(mark)
	d.Layout(geom.V2(200, 100))

	return boxSize(d, mark)
}

// boxSize is the size of n's box.
func boxSize(d *ui.Document, n *ui.Node) geom.Vec2 {
	at, _ := d.BoxOf(n)

	return geom.V2(at.W, at.H)
}

func TestTheViewportUnitsLeaveOutTheBarsTheRootAlwaysShows(t *testing.T) {
	t.Parallel()

	for rules, want := range map[string]geom.Vec2{
		"":                                                 {X: 200, Y: 100},
		"html { overflow: scroll }":                        {X: 185, Y: 85},
		"html { overflow: hidden scroll }":                 {X: 185, Y: 100},
		"html { overflow: scroll hidden }":                 {X: 200, Y: 85},
		"html { overflow: auto scroll }":                   {X: 185, Y: 100},
		"html { overflow: hidden }":                        {X: 200, Y: 100},
		"html { overflow: auto } body { height: 500px }":   {X: 200, Y: 100},
		"body { overflow: scroll }":                        {X: 200, Y: 100},
		"html { overflow: scroll; scrollbar-width: none }": {X: 200, Y: 100},
		"html { overflow: scroll } html::-webkit-scrollbar { width: 30px; height: 20px }": {X: 170, Y: 80},
	} {
		assert.Equal(t, want, viewportUnits(rules), "%q", rules)
	}
}

func TestTheViewportUnitsIgnoreOverlayBars(t *testing.T) {
	t.Parallel()

	got := viewportUnits("html { overflow: scroll }", ui.OverlayScrollbars())

	assert.Equal(t, geom.V2(200, 100), got)
}

func TestTheRootAndTheMediaQueriesReadTheWholeViewport(t *testing.T) {
	t.Parallel()
	d := usual.Document(ui.ScrollingViewport(), css.CSS(`
html {
  overflow: scroll;
  padding-left: 10vw;
}
body {
  margin: 0;
}
@media (width = 100vw) {
  .mark {
    width: 40px;
    height: 10px;
  }
}`))
	mark := html.Div(ui.Class("mark"))
	d.Body().Append(mark)

	d.Layout(geom.V2(200, 100))

	at, _ := d.BoxOf(mark)
	assert.InDelta(t, 20, at.X, 0.01, "the root's padding")
	assert.InDelta(t, 40, at.W, 0.01, "the media query")
}

func TestTheViewportUnitsFollowTheRootsOverflow(t *testing.T) {
	t.Parallel()
	d := usual.Document(ui.ScrollingViewport(), css.CSS(viewportUnitsSheet))
	mark, contained := html.Div(ui.Class("mark")), html.Div(ui.Class("contained"))
	d.Body().Append(html.Div(mark, contained))
	root := d.HTML()

	for _, step := range []struct {
		name  string
		moved func()
		want  geom.Vec2
	}{
		{"at first", func() {}, geom.V2(200, 100)},
		{"scrolling", func() { root.AddClass("scrolls") }, geom.V2(185, 85)},
		{"no more", func() { root.RemoveClass("scrolls") }, geom.V2(200, 100)},
	} {
		step.moved()

		d.Layout(geom.V2(200, 100))

		assert.Equal(t, step.want, boxSize(d, mark), "vw, %s", step.name)
		assert.Equal(t, step.want, boxSize(d, contained), "cqw, %s", step.name)
	}
}
