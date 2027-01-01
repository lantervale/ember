package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAnItemStacksByItsZIndexAlone changes the z-index of an item without a position, then
// whether its container has items, each frame held to a whole paint.
func TestAnItemStacksByItsZIndexAlone(t *testing.T) {
	t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
	const sheet = `
		.holder { display: flex; }
		.item { width: 100px; height: 40px; margin-right: -100px; flex: none; background: red; }
		.placed { position: relative; background: blue; }
		.high { z-index: 1; }
	`
	first, second := Div(Class("item")), Div(Class("item", "placed"))
	holder := Div(Class("holder"), first, second)
	d := usualDocument(sheetText(sheet))
	d.Body().Append(holder)
	win := platform.NewWindow(platform.Size(200, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	onTop := func() *Node {
		w.RunFrames(2)
		at := d.BorderBox(first)

		return d.ElementAt(geom.V2(at.X+50, at.Y+20))
	}

	assert.True(t, onTop() == second, "no z-index")
	first.AddClass("high")
	assert.True(t, onTop() == first, "an item with one")
	first.RemoveClass("high")
	assert.True(t, onTop() == second, "without it again")
}
