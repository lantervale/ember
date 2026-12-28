package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
)

func TestAPointerMoveAloneRepaintsNothing(t *testing.T) {
	button := Button(Text("Hover me"))
	d := usualDocument(sheetText("button:hover { background: red }"))
	d.Body().Append(button)
	win := platform.NewWindow(platform.Size(320, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	in := win.Input()
	// The first move names the mouse as the input device, a style change.
	in.SetMouse(geom.V2(300, 190))
	w.RunFrames(2)
	was := repaintsIn(w)

	in.SetMouse(geom.V2(305, 195))
	w.RunFrames(1)

	assert.Equal(t, was, repaintsIn(w), "nothing under the pointer changed")

	in.SetMouse(geom.V2(310, 180))
	w.RunFrames(1)

	assert.Equal(t, was, repaintsIn(w), "nor on the next move")

	in.SetMouse(d.BorderBox(button).Center())
	w.RunFrames(1)

	assert.Equal(t, was+1, repaintsIn(w), "the button is hovered, its background changed")
	was = repaintsIn(w)

	in.SetKey(input.KeyA, true)
	w.RunFrames(1)

	assert.Equal(t, was+1, repaintsIn(w), "a key repaints as before")
}
