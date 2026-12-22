package desktop //nolint:testpackage // tests the driver's sleep between frames on demand

import (
	"sync"
	"testing"
	"time"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
)

func TestALoopOnDemandWaitsForWhatAsked(t *testing.T) {
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

	wait, forever := onDemandWait(now, true, time.Time{})

	assert.Equal(t, time.Duration(0), wait, "a frame asked for runs at once")
	assert.False(t, forever)

	wait, forever = onDemandWait(now, false, time.Time{})

	assert.True(t, forever, "nothing asked: an event wakes the loop")
	assert.Equal(t, time.Duration(0), wait)

	wait, forever = onDemandWait(now, false, now.Add(300*time.Millisecond))

	assert.Equal(t, 300*time.Millisecond, wait, "a frame asked for later waits until then")
	assert.False(t, forever)

	wait, _ = onDemandWait(now, false, now.Add(-time.Second))

	assert.Equal(t, time.Duration(0), wait, "a time gone by runs at once")

	wait, forever = onDemandWait(now, true, now.Add(time.Second))

	assert.Equal(t, time.Duration(0), wait, "a frame asked for now wins over a later one")
	assert.False(t, forever)
}

// driverOf is a driver holding those windows open.
func driverOf(windows ...*platform.Window) *driver {
	d := &driver{natives: map[*platform.Window]*native{}}
	for _, win := range windows {
		d.natives[win] = &native{window: win}
	}

	return d
}

func TestTheLoopSleepsOnlyOnceEveryWindowDrawsOnDemand(t *testing.T) {
	now := time.Now()

	on, _, _ := driverOf().demand(now)

	assert.False(t, on, "no window: the fixed step paces the loop")

	on, _, _ = driverOf(platform.NewWindow(platform.FramesOnDemand()), platform.NewWindow()).demand(now)

	assert.False(t, on, "a window drawing every frame keeps the loop turning")

	on, _, forever := driverOf(platform.NewWindow(platform.FramesOnDemand())).demand(now)

	assert.True(t, on)
	assert.True(t, forever)

	d := driverOf(platform.NewWindow(platform.FramesOnDemand()))
	d.capturing = true
	on, _, _ = d.demand(now)

	assert.False(t, on, "a capture draws every frame, its scripts play by frame")
}

func TestAFrameAskedOfAnyWindowWakesTheLoop(t *testing.T) {
	now := time.Now()
	first := platform.NewWindow(platform.FramesOnDemand())
	second := platform.NewWindow(platform.FramesOnDemand())
	d := driverOf(first, second)

	second.RequestFrame()
	on, wait, forever := d.demand(now)

	assert.True(t, on)
	assert.Equal(t, time.Duration(0), wait)
	assert.False(t, forever)

	first.RequestFrameAt(now.Add(time.Second))
	second.RequestFrameAt(now.Add(200 * time.Millisecond))
	_, wait, forever = d.demand(now)

	assert.Equal(t, 200*time.Millisecond, wait, "the earliest time any window asked for")
	assert.False(t, forever)

	_, _, forever = d.demand(now)

	assert.True(t, forever, "each request is taken once")
}

func TestInputInTheFrameBeforeAsksForOneMore(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())
	d := driverOf(win)
	in := win.Input()
	in.SetMouse(geom.V2(10, 10))
	inputfeed.Of(in).BeginFrame()

	_, wait, forever := d.demand(time.Now())

	assert.Equal(t, time.Duration(0), wait, "what the input changed is read the frame after")
	assert.False(t, forever)

	inputfeed.Of(in).BeginFrame()
	_, _, forever = d.demand(time.Now())

	assert.True(t, forever, "a quiet frame lets the loop sleep")
}

func TestAnEventWaitingAsksForTheFrameThatReadsIt(t *testing.T) {
	d := driverOf(platform.NewWindow(platform.FramesOnDemand()))
	d.world = world.New()

	_, _, forever := d.demand(time.Now())

	assert.True(t, forever)

	world.Emit(d.world, struct{}{})
	_, wait, forever := d.demand(time.Now())

	assert.Equal(t, time.Duration(0), wait, "a system reads it in the next frame")
	assert.False(t, forever)
}

func TestAWindowThatKeptItsFrameIsNotDrawnAgain(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())
	d := driverOf(win)
	d.world = world.New()
	n := d.natives[win]
	n.frame = &wgpu.Texture{}

	assert.False(t, d.keeps(n), "nothing drew")

	win.BeginDrawing()
	win.Drawing()
	win.DrewKept()

	assert.True(t, d.keeps(n))

	n.frame = nil

	assert.False(t, d.keeps(n), "never shown yet")

	n.frame = &wgpu.Texture{}
	win.Capture("shot.png")

	assert.False(t, d.keeps(n), "a capture reads the frame")

	win.TakeCapture()
	d.recording = true

	assert.False(t, d.keeps(n), "a GIF records every frame")

	d.recording = false
	win.SetFramesOnDemand(false)

	assert.False(t, d.keeps(n), "a window drawing every frame")
}

func TestAHiddenRunOnDemandHoldsItsPaceBetweenFrames(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())
	d := driverOf(win)
	d.pace = 1.0 / 100
	d.last = time.Now()
	win.RequestFrame()

	_, wait, _ := d.demand(time.Now())
	began := time.Now()
	d.holdPace()
	held := time.Since(began)

	assert.Equal(t, time.Duration(0), wait, "the frame asked for ends the sleep at once")
	assert.GreaterOrEqual(t, held, 8*time.Millisecond, "and comes no sooner than the pace")

	d.last = time.Now().Add(-20 * time.Millisecond)
	began = time.Now()
	d.holdPace()

	assert.Less(t, time.Since(began), 5*time.Millisecond, "a pace already over holds nothing")

	d.pace = 0
	d.last = time.Now()
	began = time.Now()
	d.holdPace()

	assert.Less(t, time.Since(began), 5*time.Millisecond, "a visible run has no pace")
}

// noting is a backend that notes being woken.
type noting struct {
	platform.Backend
	woken int
}

func (k *noting) Wake() { k.woken++ }

func TestARequestWakesTheLoopOnlyAroundItsSleep(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())
	backend := &noting{}
	win.Attach(backend)
	d := driverOf(win)

	win.RequestFrame()

	assert.Equal(t, 0, backend.woken, "during a frame, the request is taken as the sleep is decided")

	d.sleeping(true)
	d.wanted(time.Now())
	win.RequestFrame()

	assert.Equal(t, 1, backend.woken, "after the take and before the sleep, the request must wake it")

	d.sleeping(false)
	win.RequestFrame()

	assert.Equal(t, 1, backend.woken)
}

// waking is a backend whose wakes are counted on a channel.
type waking struct {
	platform.Backend
	woken chan struct{}
}

func (k *waking) Wake() { k.woken <- struct{}{} }

func TestNoRequestIsLostBetweenTheTakeAndTheSleep(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())
	backend := &waking{woken: make(chan struct{}, 4)}
	win.Attach(backend)
	d := driverOf(win)
	var requests sync.WaitGroup
	for range 500 {
		d.sleeping(true)
		requests.Go(win.RequestFrame)
		_, forever := d.wanted(time.Now())
		if forever {
			select {
			case <-backend.woken:
			case <-time.After(time.Second):
				t.Fatal("a request after the take did not wake the loop: it would sleep until the next event")
			}
		}
		requests.Wait()
		d.sleeping(false)
		for len(backend.woken) > 0 {
			<-backend.woken
		}
	}
}

func TestARunCountingItsFramesDrawsEveryFrameToItsCount(t *testing.T) {
	d := driverOf(platform.NewWindow(platform.FramesOnDemand()))
	set := runSettings{maxFrames: 5}

	d.applySettings(set)
	on, _, _ := d.demand(time.Now())

	assert.False(t, on, "EMBER_FRAMES=5 on a still page: five frames come, at the run's pace, then it quits")

	d = driverOf(platform.NewWindow(platform.FramesOnDemand()))
	d.applySettings(runSettings{})
	on, _, _ = d.demand(time.Now())

	assert.True(t, on, "without a count, the window sleeps between frames")
}
