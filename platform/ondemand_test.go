package platform_test

import (
	"testing"
	"time"

	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
)

// waker is a backend that notes being woken.
type waker struct {
	platform.Backend
	woken chan struct{}
}

func (k *waker) Wake() { k.woken <- struct{}{} }

func TestAWindowDrawsEveryFrameUnlessAskedForFramesOnDemand(t *testing.T) {
	win := platform.NewWindow()

	assert.False(t, win.FramesOnDemand())

	win = platform.NewWindow(platform.FramesOnDemand())

	assert.True(t, win.FramesOnDemand())

	win.SetFramesOnDemand(false)

	assert.False(t, win.FramesOnDemand())
}

func TestAFrameAskedForIsTakenOnce(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())

	now, at := win.TakeFrameRequest()

	assert.False(t, now)
	assert.True(t, at.IsZero())

	win.RequestFrame()
	now, at = win.TakeFrameRequest()

	assert.True(t, now)
	assert.True(t, at.IsZero())

	now, _ = win.TakeFrameRequest()

	assert.False(t, now, "taken once")
}

func TestTheEarliestDeadlineIsKept(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())
	later := time.Date(2026, 12, 15, 10, 0, 1, 0, time.UTC)
	sooner := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

	win.RequestFrameAt(later)
	win.RequestFrameAt(sooner)
	win.RequestFrameAt(later)
	now, at := win.TakeFrameRequest()

	assert.False(t, now)
	assert.Equal(t, sooner, at)

	_, at = win.TakeFrameRequest()

	assert.True(t, at.IsZero(), "taken once")
}

func TestARequestFromAnyGoroutineWakesTheBackend(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())
	backend := &waker{woken: make(chan struct{}, 2)}
	win.Attach(backend)
	win.LoopSleeps(true)

	go win.RequestFrame()
	go win.RequestFrameAt(time.Now().Add(time.Second))

	for range 2 {
		select {
		case <-backend.woken:
		case <-time.After(time.Second):
			t.Fatal("the backend was not woken")
		}
	}
	now, at := win.TakeFrameRequest()

	assert.True(t, now)
	assert.False(t, at.IsZero())
}

func TestABackendThatCannotWakeIsAskedAllTheSame(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())
	win.Attach(&blind{})

	win.RequestFrame()
	now, _ := win.TakeFrameRequest()

	assert.True(t, now)
}

func TestARequestWhileTheLoopIsAwakePostsNoWake(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())
	backend := &waker{woken: make(chan struct{}, 2)}
	win.Attach(backend)

	win.RequestFrame()
	win.RequestFrameAt(time.Now().Add(time.Second))

	assert.Empty(t, backend.woken, "the loop runs a frame: it takes the request as it decides its sleep")
	now, at := win.TakeFrameRequest()
	assert.True(t, now)
	assert.False(t, at.IsZero())

	win.LoopSleeps(true)
	win.RequestFrame()

	assert.Len(t, backend.woken, 1, "the loop sleeps: the request wakes it")

	win.LoopSleeps(false)
	win.RequestFrame()

	assert.Len(t, backend.woken, 1)
}
