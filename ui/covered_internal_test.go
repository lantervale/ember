package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// TestWhatACanvasAFrameOrAnSvgHoldsIsInTheTreeAndNotDrawn puts elements in each, changes
// them, and moves a shown one in and out.
func TestWhatACanvasAFrameOrAnSvgHoldsIsInTheTreeAndNotDrawn(t *testing.T) {
	size := geom.V2(400, 300)
	for _, tag := range []dom.Tag{dom.Canvas, dom.Iframe, dom.Svg} {
		t.Run(tag.String(), func(t *testing.T) {
			d := usualDocument(sheetText(`
				.box:has(.on) { padding-left: 9px; }
				.holder:empty { margin-left: 5px; }
			`))
			holder := element(tag, Class("holder"))
			after := element(dom.Div, Text("after"))
			box := element(dom.Div, Class("box"), holder, after)
			d.Body().Append(box)
			d.Layout(size)
			alone, below := d.BorderBox(holder), d.BorderBox(after)
			require.Positive(t, alone.W)

			inner := element(dom.Div, Text("no canvas here"))
			holder.Append(inner)
			laid := dom.Data(holder).Dirty&dom.DirtyLayout != 0
			assert.Equal(t, tag == dom.Svg, laid, "an svg is drawn from what it holds, no other is laid out again")
			d.Layout(size)
			assert.Equal(t, alone.X-5, d.BorderBox(holder).X, "it is not empty")
			assert.Equal(t, below, d.BorderBox(after))
			assertCovered(t, d, inner)

			inner.AddClass("on")
			d.Layout(size)
			assert.Equal(t, alone.X-5+9, d.BorderBox(holder).X, "a :has() reads what it holds")

			holder.Append(after)
			d.Layout(size)
			assertCovered(t, d, after)

			box.Append(after)
			d.Layout(size)
			assert.Equal(t, below.W-9, d.BorderBox(after).W, "shown again outside")
		})
	}
}

func assertCovered(t *testing.T, d *Document, n *Node) {
	t.Helper()
	data := dom.Data(n)
	assert.Zero(t, d.BorderBox(n))
	assert.Nil(t, data.Style)
	assert.Nil(t, data.Placed)
	assert.Zero(t, data.Dirty)
	assert.Nil(t, d.tree.Of[n])
	assert.NotNil(t, d.trans.Element(n).Style(), "a program may ask for its style")
}
