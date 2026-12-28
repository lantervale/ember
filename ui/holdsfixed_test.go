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

// TestTheRootHoldsAFixedBoxUnlessItOnlyFiltersIt scrolls a page whose root has each style: a
// fixed box the root holds scrolls away, any other stays in the window. The answers are
// Chrome 158's.
func TestTheRootHoldsAFixedBoxUnlessItOnlyFiltersIt(t *testing.T) {
	const top, scrolled = 10, 200

	for style, held := range map[string]bool{
		"":                           false,
		"filter: blur(0)":            false,
		"backdrop-filter: blur(1px)": false,
		"contain: layout":            true,
		"contain: paint":             true,
		"perspective: none":          false,
		"perspective: 100px":         true,
		"will-change: transform":     true, "will-change: contain": true, "will-change: filter": false,
		"will-change: position": false,
		"translate: 0px":        true,
	} {
		t.Run(style, func(t *testing.T) {
			doc := usual.Document(ui.ScrollingViewport(), css.CSS(`
				html { `+style+` }
				body { margin: 0; height: 3000px; }
				div { position: fixed; top: 10px; left: 0; width: 5px; height: 5px; }
			`))
			fixed := html.Div()
			doc.Body().Append(fixed)
			size := geom.V2(400, 300)
			doc.Layout(size)
			ui.ScrollTo(doc, doc.HTML(), geom.V2(0, scrolled))
			doc.Layout(size)

			want := float32(top)
			if held {
				want -= scrolled
			}
			shown, _ := ui.TransformedBox(doc, fixed)

			assert.InDelta(t, want, shown.Y, 0.01)
		})
	}
}

// TestABoxGivesAFixedOneBackOnceItsStyleIsTakenOff sets on a laid out box, and takes off it,
// each style that makes it hold fixed and absolute boxes: they go to it, then back to the
// window.
func TestABoxGivesAFixedOneBackOnceItsStyleIsTakenOff(t *testing.T) {
	const holder, inset = 100, 30

	for _, style := range []string{
		"transform: translate(0)", "translate: 0px", "scale: 1", "rotate: 0deg",
		"perspective: 100px", "filter: blur(0)", "backdrop-filter: blur(1px)",
		"contain: layout", "contain: paint", "contain: strict", "content-visibility: auto",
		"will-change: transform", "will-change: perspective", "will-change: filter", "will-change: contain",
	} {
		t.Run(style, func(t *testing.T) {
			doc := usual.Document(css.CSS(`
				body { margin: 0; }
				.holder { margin: 100px 0 0 100px; width: 200px; height: 50px; }
				.fixed { position: fixed; }
				.absolute { position: absolute; }
				.fixed, .absolute { top: 30px; left: 30px; width: 5px; height: 5px; }
			`))
			fixed := html.Div(ui.Class("fixed"))
			absolute := html.Div(ui.Class("absolute"))
			box := html.Div(ui.Class("holder"), html.Div(fixed, absolute))
			doc.Body().Append(box)
			places := func(written string) [2]geom.Vec2 {
				box.SetAttr("style", written)
				doc.Layout(geom.V2(400, 300))
				a, b := doc.BorderBox(fixed), doc.BorderBox(absolute)

				return [2]geom.Vec2{geom.V2(a.X, a.Y), geom.V2(b.X, b.Y)}
			}
			window := [2]geom.Vec2{geom.V2(inset, inset), geom.V2(inset, inset)}
			held := [2]geom.Vec2{geom.V2(holder+inset, holder+inset), geom.V2(holder+inset, holder+inset)}

			assert.Equal(t, window, places(""), "before")
			assert.Equal(t, held, places(style), "set")
			assert.Equal(t, window, places(""), "taken off")
		})
	}
}
