package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/cull"
)

// A block in an inline element cuts it in parts, each a box of its own.
func TestTheInkFollowsAnInlineElementABlockCutsAsItMoves(t *testing.T) {
	for name, class := range map[string]string{
		"it fades, so it stacks": "fades",
		"its shadow moves away":  "far",
	} {
		t.Run(name, func(t *testing.T) {
			var differ []string
			defer cull.Set(cull.Check, func(what string) { differ = append(differ, what) })()
			inline := html.Span(ui.Text("words"), html.Div(ui.Class("block")), ui.Text("more"))
			scroller := html.Div(ui.Class("scroller"), inline)
			badge := html.Div(ui.Class("badge"))
			l := liveDoc(t, scroller, badge)
			css.AddSheet(l.doc, `
				.scroller { overflow: auto; height: 60px; width: 200px }
				.block { height: 300px; background: #c00 }
				.badge { position: relative; height: 10px; margin-top: -30px; background: #00c }
				.fades { opacity: 0.5 }
				.far { box-shadow: 0 -90px 0 0 #00c }
				span { transition: opacity 200ms, box-shadow 200ms }`)
			l.frames(2)

			inline.AddClass(class)
			l.frames(6)
			inline.RemoveClass(class)
			l.frames(20)

			assert.Empty(t, differ)
		})
	}
}
