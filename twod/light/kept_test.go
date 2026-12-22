package light //nolint:testpackage // shares the package's scene helper

import (
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/twod"
	"github.com/stretchr/testify/assert"
)

func TestALitWindowNeverKeepsItsFrame(t *testing.T) {
	w, win, _ := scene(t)
	w.RunFrames(1)
	win.Drawing()
	win.DrewKept()

	assert.True(t, win.FrameKept(), "no light")

	layer := twod.NewLayer(0, Lit()).Add(NewPoint(200, color.White, At(0, 0)))
	win.Add(layer)
	w.AddEntities(layer)
	w.RunFrames(2)
	win.Drawing()
	win.DrewKept()

	assert.False(t, win.FrameKept(), "its lights are drawn afresh each frame")
}
