package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestATipIsCentredAsFarAsItsContainerGoes has the middle of the anchor out of the box that
// places the tip, on its left.
func TestATipIsCentredAsFarAsItsContainerGoes(t *testing.T) {
	const sheet = `
		.box { position: relative; width: 80px; height: 30px; }
		.anchor { position: absolute; left: -20px; width: 10px; height: 10px; anchor-name: --a; }
		.tip { position: absolute; width: 20px; height: 10px; position-anchor: --a; }
	`
	for value, want := range map[string]float32{
		"justify-self: anchor-center":                         0,
		"justify-self: safe anchor-center":                    0,
		"justify-self: unsafe anchor-center":                  -25,
		"justify-self: anchor-center; left: 6px":              6,
		"justify-self: anchor-center; left: 3px; width: auto": 3,
	} {
		tip := Div(Class("tip"), Attr("style", value))
		box := Div(Class("box"), Div(Class("anchor")), tip)
		d := usualDocument(sheetText(sheet))
		d.Body().Append(box)

		d.Layout(geom.V2(400, 300))

		assert.InDelta(t, want, d.BorderBox(tip).X-d.BorderBox(box).X, 0.01, value)
	}
}

// TestAnInlineThatEndsWithABlockPlacesUpToTheEndOfItsContainer has nothing in the inline
// after the block but the box it places.
func TestAnInlineThatEndsWithABlockPlacesUpToTheEndOfItsContainer(t *testing.T) {
	tip := Div(Attr("style", "position: absolute; inset: 0"))
	block := Div(Attr("style", "width: 60px; height: 10px"))
	holder := Div(Attr("style", "width: 200px"), Span(Attr("style", "position: relative"), Text("aa "), block, tip))
	d := usualDocument()
	d.Body().Append(holder)

	d.Layout(geom.V2(400, 300))

	assert.InDelta(t, 200, d.BorderBox(tip).W, 0.01)
	assert.InDelta(t, d.BorderBox(holder).H, d.BorderBox(tip).H, 0.01)
}
