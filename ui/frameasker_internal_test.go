package ui

import (
	"testing"
	"time"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/fonts"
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

func TestTheMachinesFontsLandingOffTheFrameAskForAFrame(t *testing.T) {
	d := usualDocument(SystemFonts())
	d.fonts.Await()
	win := platform.NewWindow(platform.Size(320, 200), platform.FramesOnDemand())
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	win.TakeFrameRequest()

	d.fonts.Scan(fonts.ScanDirs(t.TempDir()))

	assert.Eventually(t, func() bool {
		now, _ := win.TakeFrameRequest()

		return now
	}, 5*time.Second, time.Millisecond, "the frame that draws in them")
}

func TestWhatLandsInAPagesFirstFrameAsksForTheNext(t *testing.T) {
	d := usualDocument()
	win := platform.NewWindow(platform.Size(320, 200), platform.FramesOnDemand())
	win.Add(d)
	w := ember.New().AddEntities(win)
	d.asker.ask()

	w.RunFrames(1)
	now, _ := win.TakeFrameRequest()
	assert.True(t, now, "the page had no window to ask yet")

	w.RunFrames(1)
	win.TakeFrameRequest()
	w.RunFrames(1)
	now, _ = win.TakeFrameRequest()
	assert.False(t, now, "asked once")
}
