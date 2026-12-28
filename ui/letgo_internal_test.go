package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestWhatHidesInAnElementThatTurnedInlineStaysHidden hides an element while the block
// round it is hidden too, in a span that a float made a block until then.
func TestWhatHidesInAnElementThatTurnedInlineStaysHidden(t *testing.T) {
	size := geom.V2(400, 300)
	for name, turned := range map[string]string{
		"a float": "float",
		"a block": "block",
		"out":     "out",
	} {
		d := usualDocument(sheetText(`
			.gone { display: none; }
			.float { float: left; }
			.block { display: block; }
			.out { position: absolute; }
		`))
		secret := Div(Text("secret"))
		menu := Div(Div(secret))
		span := Span(menu)
		d.Body().Append(span)
		d.Layout(size)

		span.AddClass(turned)
		menu.AddClass("gone")
		d.Layout(size)
		span.RemoveClass(turned)
		secret.AddClass("gone")
		d.Layout(size)
		menu.RemoveClass("gone")
		d.Layout(size)

		assert.Zero(t, d.BorderBox(menu).H, "%s: the menu holds nothing that shows", name)
	}
}

func TestAnElementThatTurnedToContentsHasNoPlaceLeft(t *testing.T) {
	size := geom.V2(400, 300)
	d := usualDocument(sheetText(`
		.gone { display: none; }
		.contents { display: contents; }
		.inline { display: inline-block; }
	`))
	inner := Div()
	block := Div(Div(inner))
	span := Span(block)
	d.Body().Append(span)
	d.Layout(size)

	block.AddClass("gone")
	span.AddClass("gone")
	d.Layout(size)
	span.RemoveClass("gone")
	inner.AddClass("contents")
	d.Layout(size)
	block.AddClass("inline")
	d.Layout(size)

	assert.Equal(t, geom.Rect{}, d.BorderBox(inner))
}
