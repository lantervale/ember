package platform_test

import (
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
)

func TestAWindowKeepsItsFrameWhenEveryDrawerKeptItsDrawing(t *testing.T) {
	win := platform.NewWindow()

	assert.False(t, win.FrameKept(), "nothing drew")

	win.BeginDrawing()
	win.Drawing()
	win.DrewKept()

	assert.True(t, win.FrameKept())

	win.BeginDrawing()
	win.Drawing()
	win.Drawing()
	win.DrewKept()

	assert.False(t, win.FrameKept(), "a drawer said nothing")

	win.BeginDrawing()
	win.Drawing()
	win.DrewKept()
	win.DrewNew()

	assert.False(t, win.FrameKept(), "something drew afresh")

	win.BeginDrawing()

	assert.False(t, win.FrameKept(), "the frame before is forgotten")
}

func TestACaptureAskedForIsSeenBeforeItIsTaken(t *testing.T) {
	win := platform.NewWindow()

	assert.False(t, win.HasCapture())

	win.Capture("shot.png")

	assert.True(t, win.HasCapture())

	win.TakeCapture()

	assert.False(t, win.HasCapture())
}
