package render_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/render"
	"github.com/stretchr/testify/assert"
)

func TestAWindowShowingACameraNeverKeepsItsFrame(t *testing.T) {
	a, primary, tool := multiWindowApp()
	a.AddEntities(tool)
	eye := newEye(geom.V3(0, 5, 5), render.Camera{Window: tool})
	a.AddEntities(eye)
	a.RunFrames(1)
	for _, win := range []*platform.Window{primary, tool} {
		win.Drawing()
		win.DrewKept()
	}

	assert.True(t, primary.FrameKept(), "no camera draws in it")
	assert.False(t, tool.FrameKept(), "its camera's view is drawn afresh each frame")
}
