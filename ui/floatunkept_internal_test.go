package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// A block that places a float in its container's flow is laid out each time and not kept:
// what was kept of it before, as the item of a flex container, no longer holds.
func TestAFloatInAFlexItemStandsAsBeforeWhenFlexComesBack(t *testing.T) {
	size := geom.V2(400, 300)
	float := Div(Class("float"), Text("some words 4 "))
	item := Div(Text("some words 3 "), float)
	holder := Div(Class("flex"), item, Div(Text("some words 6 some words 6 ")))
	d := usualDocument(sheetText(`
		.flex { display: flex; }
		.float { float: left; }
	`))
	d.Body().Append(holder)
	d.Layout(size)
	words := func() geom.Rect { return d.tree.Of[item.Children()[0]].Rect() }
	first, stood := d.BorderBox(float), words()

	holder.RemoveClass("flex")
	d.Layout(size)
	assert.NotEqual(t, first, d.BorderBox(float), "beside the words, where there is room")

	holder.AddClass("flex")
	d.Layout(size)
	assert.Equal(t, first, d.BorderBox(float))
	assert.Equal(t, stood, words())
}
