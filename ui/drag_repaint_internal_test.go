package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestASelectionDraggedInAFieldPaintsTheFrame(t *testing.T) {
	c := clicking(t, Input(Attr("value", "hello brave world"), styleText("width: 300px")))
	c.press(c.at(2, 1, 0))
	before := repaintsIn(c.w)

	c.in.SetMouse(c.at(10, 1, 0))
	c.w.RunFrames(1)

	assert.Equal(t, before+1, repaintsIn(c.w), "the drag moved the selection: painted, not replayed")
	assert.Equal(t, "llo brav", c.m.Editor.Selected())
}

func TestAPointerMovedUnderNoButtonReplays(t *testing.T) {
	c := clicking(t, Input(Attr("value", "hello brave world"), styleText("width: 300px")))
	c.in.SetMouse(c.at(2, 1, 0))
	c.w.RunFrames(2)
	before := repaintsIn(c.w)

	c.in.SetMouse(c.at(10, 1, 0))
	c.w.RunFrames(1)

	assert.Equal(t, before, repaintsIn(c.w), "a pointer move alone over the field changes nothing shown")
}
