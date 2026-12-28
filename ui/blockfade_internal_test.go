package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/cull"
	"github.com/lantervale/ember/world"
)

const fadingSheet = `
.block {
	height: 20px;
	background: #ff0000;
}
.out {
	position: absolute;
	width: 20px;
}
.aside {
	float: right;
	width: 20px;
}
.wrap {
	display: contents;
}
.faint {
	opacity: 0.5;
}
.fainter {
	opacity: 0.25;
}
.slow {
	transition: opacity 200ms linear;
}
`

// What an inline element holds and does not draw fades with it all the same.
func TestABoxFadesWithTheInlineElementsHoldingIt(t *testing.T) {
	for box, held := range map[string]Arg{
		"a block":          Class("block"),
		"an absolute box":  Class("block", "out"),
		"a float":          Class("block", "aside"),
		"a box in a block": nil,
	} {
		t.Run(box, func(t *testing.T) {
			inHolders(t, func(t *testing.T, inner, outer *Node, inside float32) {
				t.Helper()
				red := Div(Class("block"))
				if held != nil {
					red = Div(held)
				} else {
					red = Div(red)
				}
				inner.Append(Span(Text("before")), red, Span(Text("after")))

				fades(t, inner, outer, inside)
			})
		})
	}
}

// inHolders calls check with an inline element of its own, alone and in others: outer is
// what the page holds, and inside how opaque the others leave what inner holds.
func inHolders(t *testing.T, check func(t *testing.T, inner, outer *Node, inside float32)) {
	t.Helper()
	t.Run("in one", func(t *testing.T) {
		inner := Span()
		check(t, inner, inner, 1)
	})
	t.Run("in one in another already faint", func(t *testing.T) {
		inner := Span()
		check(t, inner, Span(Class("faint"), inner), 0.5)
	})
	t.Run("through a box that is not drawn", func(t *testing.T) {
		inner := Span()
		check(t, inner, Span(Class("wrap", "faint"), inner), 1)
	})
}

// fades checks the red box inner holds as inner's opacity changes, at once and in a
// transition.
func fades(t *testing.T, inner, outer *Node, inside float32) {
	t.Helper()
	var differ []string
	defer cull.Set(cull.Check, func(what string) { differ = append(differ, what) })()
	w := fadingPage(outer)
	require.InDelta(t, inside, redAlpha(t, w), 0.001)

	inner.AddClass("faint")
	w.RunFrames(2)
	assert.InDelta(t, inside/2, redAlpha(t, w), 0.001, "at once")

	inner.AddClass("fainter")
	w.RunFrames(2)
	assert.InDelta(t, inside/4, redAlpha(t, w), 0.001, "from faint to fainter")

	inner.RemoveClass("fainter")
	inner.AddClass("slow")
	inner.RemoveClass("faint")
	w.RunFrames(6)
	midway := redAlpha(t, w)
	assert.Greater(t, midway, inside/4, "as the transition runs")
	assert.Less(t, midway, inside, "as the transition runs")

	w.RunFrames(20)
	assert.InDelta(t, inside, redAlpha(t, w), 0.001, "once it has run")
	assert.Empty(t, differ)
}

// The top layer is drawn over the page, out of the opacity of what holds it.
func TestAPopoverInAFaintInlineElementIsNotFaded(t *testing.T) {
	pop := Div(Class("block"), Attr("popover", "manual"))
	doc := usualDocument(sheetText(fadingSheet))
	doc.Body().Append(Span(Class("faint"), Text("text"), pop))
	doc.ShowPopover(pop, nil)

	assert.InDelta(t, 1, redAlpha(t, pageOf(doc)), 0.001)
}

func fadingPage(held *Node) *world.World {
	doc := usualDocument(sheetText(fadingSheet))
	doc.Body().Append(held)

	return pageOf(doc)
}

func pageOf(doc *Document) *world.World {
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)

	return w
}

// redAlpha is how opaque the red the frame draws is.
func redAlpha(t *testing.T, w *world.World) float32 {
	t.Helper()

	for _, v := range draw.FrontFor(w, wm.Primary(w)).Flat().Vertices {
		if v.Color.R == 1 && v.Color.G == 0 && v.Color.B == 0 {
			return v.Color.A
		}
	}
	require.Fail(t, "no red is drawn")

	return 0
}
