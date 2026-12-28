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
		at, a := tip.Box(), anchor.Box()
		assert.InDelta(t, a.X, at.X, 0.02, when)
		assert.InDelta(t, a.Y+a.H, at.Y, 0.02, when)
	}

	under("before the list scrolls")
	d.ScrollBy(list, geom.V2(0, 30))
	under("once it has scrolled")
}
