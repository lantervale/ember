package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// tall is text whose content area is an odd number of pixels taller than its line, so it
// sticks out of the line's two sides by different amounts.
const tall = `
.block { position: relative; font: 20px/1 serif; width: 300px; height: 300px }
.inline { position: relative }
.framed { border: 0 solid; border-left-width: 4px; border-right-width: 9px }
.out { position: absolute; inset: 0 }`

// filled is a positioned inline in a block of mode, laid out, and the box whose insets
// are all 0 in it.
func filled(mode, class string, inside ...*Node) (*Node, *Node) {
	d := usualDocument(sheetText(tall))
	out := I(Class("out"))
	inline := Span(Class("inline", class))
	for _, piece := range inside {
		inline.Append(piece)
	}
	inline.Append(out)
	block := Div(Class("block"), Attr("style", "writing-mode: "+mode), Text("XX "), inline)
	d.Body().Append(block)
	d.Layout(page)

	return inline, out
}

func TestAnInsetBoxFillsItsVerticalInline(t *testing.T) {
	for _, mode := range []string{"vertical-rl", "vertical-lr", "sideways-lr", "sideways-rl"} {
		t.Run(mode, func(t *testing.T) {
			inline, out := filled(mode, "", dom.NewText("XXXX"))

			assert.Equal(t, dom.BorderBoxOf(inline), dom.BorderBoxOf(out))
		})

		t.Run(mode+" with a border", func(t *testing.T) {
			inline, out := filled(mode, "framed", dom.NewText("XXXX"))

			border := dom.BorderBoxOf(inline)
			padding := geom.Rect{X: border.X + 4, Y: border.Y, W: border.W - 13, H: border.H}

			assert.Equal(t, padding, dom.BorderBoxOf(out))
		})

		t.Run(mode+" on two lines", func(t *testing.T) {
			inline, out := filled(mode, "", dom.NewText("XXXX"), Br(), dom.NewText("XXXXXXXXXX"))

			assert.Equal(t, dom.BorderBoxOf(inline).X, dom.BorderBoxOf(out).X)
			assert.Equal(t, dom.BorderBoxOf(inline).W, dom.BorderBoxOf(out).W)
		})
	}
}
