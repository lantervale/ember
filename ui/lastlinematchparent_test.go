package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// matchParentSheet has blocks 300 wide and a mark 20 wide, their lines' only content.
const matchParentSheet = `
body {
  margin: 0;
}
.outer {
  width: 300px;
}
.start {
  text-align-last: start;
}
.end {
  text-align-last: end;
}
.center {
  text-align-last: center;
}
.rtl {
  direction: rtl;
}
.matching {
  text-align-last: match-parent;
}
.mark {
  display: inline-block;
  width: 20px;
  height: 10px;
}`

// matchingPage is a right-to-left block of text-align-last: match-parent round kids, in one
// of the classes class names.
func matchingPage(class string, kids ...ui.Arg) (*ui.Document, *ui.Node) {
	inner := html.Div(append([]ui.Arg{ui.Class("matching", "rtl")}, kids...)...)
	classes := append([]string{"outer"}, strings.Fields(class)...)
	outer := html.Div(ui.Class(classes...), inner)
	d := usual.Document(css.CSS(matchParentSheet))
	d.Body().Append(outer)
	d.Layout(geom.V2(400, 300))

	return d, outer
}

func TestMatchParentTakesTheSideOfItsParentsLastLine(t *testing.T) {
	t.Parallel()

	for class, want := range map[string]float32{
		"start":     0,
		"end":       280,
		"center":    140,
		"start rtl": 280,
		"end rtl":   0,
		"":          280,
	} {
		mark := html.Span(ui.Class("mark"))
		d, _ := matchingPage(class, mark)

		at, _ := d.BoxOf(mark)

		assert.InDelta(t, want, at.X, 0.01, "a parent of class %q", class)
	}
}

func TestMatchParentFollowsItsParent(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(outer *ui.Node){
		"another side": func(outer *ui.Node) {
			outer.RemoveClass("end")
			outer.AddClass("start")
		},
		"another direction": func(outer *ui.Node) { outer.AddClass("rtl") },
	} {
		mark := html.Span(ui.Class("mark"))
		d, outer := matchingPage("end", mark)

		change(outer)
		d.Layout(geom.V2(400, 300))

		at, _ := d.BoxOf(mark)
		assert.InDelta(t, 0, at.X, 0.01, name)
	}
}

func TestMatchParentAlignsTheTextBesideABlock(t *testing.T) {
	t.Parallel()
	mark := html.Span(ui.Class("mark"))

	d, _ := matchingPage("start", mark, html.Div(ui.Text("a block")))

	at, _ := d.BoxOf(mark)
	assert.InDelta(t, 0, at.X, 0.01)
}

func TestAnElementInheritsMatchParent(t *testing.T) {
	t.Parallel()
	mark := html.Span(ui.Class("mark"))

	d, _ := matchingPage("start", html.Div(mark))

	at, _ := d.BoxOf(mark)
	assert.InDelta(t, 0, at.X, 0.01)
}
