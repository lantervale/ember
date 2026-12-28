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
