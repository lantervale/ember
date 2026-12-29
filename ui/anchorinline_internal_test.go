package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestAnAnchoredTipIsMeasuredFromTheInlineThatPlacesIt puts a tip under its anchor, both in
// an inline element that places the tip, in a list away from the page's corner that scrolls.
func TestAnAnchoredTipIsMeasuredFromTheInlineThatPlacesIt(t *testing.T) {
	const sheet = `
		.list { width: 200px; height: 100px; margin: 40px; overflow: scroll; }
		.placing { position: relative; }
		.anchor { anchor-name: --a; }
		.tip { position: absolute; top: anchor(--a bottom); left: anchor(--a left); width: 20px; height: 10px; }
		.tall { height: 300px; }
	`
	anchor, tip := Span(Class("anchor"), Text("bb")), Div(Class("tip"))
	round := Span(Class("placing"), Text("aa "), anchor, tip)
	list := Div(Class("list"), Div(Text("x "), round), Div(Class("tall")))
	d := usualDocument(sheetText(sheet))
	d.Body().Append(list)
	size := geom.V2(400, 300)
	under := func(when string) {
		d.Layout(size)
		at, a := d.BorderBox(tip), d.BorderBox(anchor)
		assert.InDelta(t, a.X, at.X, 0.02, when)
		assert.InDelta(t, a.Y+a.H, at.Y, 0.02, when)
	}

	under("before the list scrolls")
	d.ScrollBy(list, geom.V2(0, 30))
	under("once it has scrolled")
}

// TestATipInAnInlineTakesAnAnchorFromTheSameLines puts the anchor beside the inline element
// that places the tip, and then a block between the two, which leaves the tip no anchor.
func TestATipInAnInlineTakesAnAnchorFromTheSameLines(t *testing.T) {
	anchor := Div(Attr("style", "display: inline-block; width: 27px; height: 5px; anchor-name: --a"))
	between := Div(Text("b"))
	tip := Div(Attr("style", "position: absolute; height: 5px; width: anchor-size(--a width)"))
	placing := Span(Attr("style", "position: relative"), Text("cc "), tip)
	row := Div(anchor, between, placing)
	d := usualDocument()
	d.Body().Append(row)
	width := func() float32 {
		d.Layout(geom.V2(400, 300))

		return d.BorderBox(tip).W
	}

	assert.Zero(t, width())
	between.Remove()
	assert.InDelta(t, 27, width(), 0.01)
}
