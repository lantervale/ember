package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
)

func TestAPictureLandingOffTheFrameAsksForAFrame(t *testing.T) {
	a := &asked{pictures: map[string][]byte{"photo.png": picture(t, 4, 4)}}
	d := NewDocument(FetchImages(a.fetch))
	d.Body().Append(Img(Attr("src", "photo.png")))
	win := platform.NewWindow(platform.Size(320, 200), platform.FramesOnDemand())
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)
	win.TakeFrameRequest()

	d.fetching.Wait()
	now, _ := win.TakeFrameRequest()

	assert.True(t, now, "the frame that shows the picture")
}
