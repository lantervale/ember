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
.wrap {
	display: contents;
}
.faint {
	opacity: 0.5;
}
.slow {
	transition: opacity 200ms linear;
}
`

// A block in an inline element is drawn outside it, and fades with it all the same.
func TestABlockFadesWithTheInlineElementsHoldingIt(t *testing.T) {
	for name, c := range map[string]struct {
		inner, outer *Node
		inside       float32
	}{
		"one":                             {inner: Span(), inside: 1},
		"one in another already faint":    {inner: Span(), outer: Span(Class("faint")), inside: 0.5},
		"through a box that is not drawn": {inner: Span(), outer: Span(Class("wrap", "faint")), inside: 1},
	} {
		t.Run(name, func(t *testing.T) {
			var differ []string
			defer cull.Set(cull.Check, func(what string) { differ = append(differ, what) })()
			c.inner.Append(Span(Text("before")), Div(Class("block")), Span(Text("after")))
			held := c.inner
			if c.outer != nil {
				c.outer.Append(held)
				held = c.outer
			}
			w := fadingPage(held)
			require.InDelta(t, c.inside, redAlpha(t, w), 0.001)

			c.inner.AddClass("faint")
			w.RunFrames(2)
			assert.InDelta(t, c.inside/2, redAlpha(t, w), 0.001, "at once")

			c.inner.AddClass("slow")
			c.inner.RemoveClass("faint")
			w.RunFrames(6)
			midway := redAlpha(t, w)
			assert.Greater(t, midway, c.inside/2, "as the transition runs")
			assert.Less(t, midway, c.inside, "as the transition runs")

			w.RunFrames(20)
			assert.InDelta(t, c.inside, redAlpha(t, w), 0.001, "once it has run")
			assert.Empty(t, differ)
		})
	}
}

func fadingPage(held *Node) *world.World {
	doc := usualDocument(sheetText(fadingSheet))
	doc.Body().Append(held)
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
