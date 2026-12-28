package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
)

func TestAPictureLandingOffTheFrameAsksForAFrame(t *testing.T) {
	gate := make(chan struct{})
	photo := picture(t, 4, 4)
	d := usualDocument(FetchImages(func(string, RequestModifiers) ([]byte, error) {
		<-gate
		return photo, nil
	}))
	d.Body().Append(Img(Attr("src", "photo.png")))
	win := platform.NewWindow(platform.Size(320, 200), platform.FramesOnDemand())
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)
	win.TakeFrameRequest()

	close(gate)
	d.fetching.Wait()
	now, _ := win.TakeFrameRequest()

	assert.True(t, now, "the frame that shows the picture")
}
