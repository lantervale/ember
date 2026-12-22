package desktop

import (
	"fmt"
	"os"
	"time"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/platform"
)

// Wake wakes the loop out of its sleep, from any goroutine.
func (n *native) Wake() { glfw.PostEmptyEvent() }

// demand reports whether the loop sleeps between frames, which it does
// once every open window draws on demand (platform.FramesOnDemand) and
// no capture runs nor a count of frames (EMBER_FRAMES), and then how long: none when a frame was asked
// for or input arrived in the frame before, until the earliest time one
// was asked for, or until an event, forever.
func (d *driver) demand(now time.Time) (bool, time.Duration, bool) {
	if !d.onDemand() {
		return false, 0, false
	}
	wait, forever := d.wanted(now)

	return true, wait, forever
}

// onDemand reports whether every open window draws on demand, and no
// capture runs nor a count of frames: the loop then sleeps between frames.
func (d *driver) onDemand() bool {
	if len(d.natives) == 0 || d.capturing || d.counting {
		return false
	}
	for _, n := range d.natives {
		if !n.window.FramesOnDemand() {
			return false
		}
	}

	return true
}

// sleeping tells every window whether the loop is about to sleep: a
// request then wakes it, where one made during a frame is simply taken.
func (d *driver) sleeping(on bool) {
	for _, n := range d.natives {
		n.window.LoopSleeps(on)
	}
}

// wanted is how long the loop on demand sleeps, taking what the windows
// were asked for: none when a frame was asked for or input arrived in
// the frame before, until the earliest time one was asked for, or until
// an event, forever.
func (d *driver) wanted(now time.Time) (time.Duration, bool) {
	events := d.eventsWaiting()
	asked := events
	var at time.Time
	for _, n := range d.natives {
		wantedNow, wantedAt := n.window.TakeFrameRequest()
		changed := inputfeed.Of(n.window.Input()).Changed()
		asked = asked || wantedNow || changed
		at = earliest(at, wantedAt)
		traceWake(n.window, events, wantedNow, changed, wantedAt)
	}

	return onDemandWait(now, asked, at)
}

// holdPace keeps a hidden run's pace (EMBER_HIDDEN_FPS) as a floor
// between frames on demand: a frame asked for, or an event that ended the
// sleep early, comes no sooner than the pace since the frame before
// began. It is a plain sleep, which no further event cuts short.
func (d *driver) holdPace() {
	wait := d.paced()
	if wait > 0 {
		time.Sleep(wait)
	}
}

// traceWake prints, under EMBER_TRACE_WAKES, what asked for the next frame
// of win: for a program that wakes when it should sleep.
func traceWake(win *platform.Window, events, wantedNow, changed bool, wantedAt time.Time) {
	if !events && !wantedNow && !changed && wantedAt.IsZero() {
		return
	}
	if os.Getenv("EMBER_TRACE_WAKES") == "" {
		return
	}
	fmt.Fprintf(
		os.Stderr,
		"wake: %q events=%t asked=%t input=%t at=%t\n",
		win.Title(),
		events,
		wantedNow,
		changed,
		!wantedAt.IsZero(),
	)
}

// eventsWaiting reports whether an event of the World waits for the
// frame that reads it.
func (d *driver) eventsWaiting() bool {
	if d.world == nil {
		return false
	}

	return d.world.EventsWaiting()
}

// onDemandWait is how long a loop on demand waits before its next frame:
// none when a frame was asked for, what is left until at when one was
// asked for then, and forever, until an event, when nothing asked.
func onDemandWait(now time.Time, asked bool, at time.Time) (time.Duration, bool) {
	if asked {
		return 0, false
	}
	if at.IsZero() {
		return 0, true
	}

	return max(0, at.Sub(now)), false
}

// earliest is the earlier of two times, a zero one standing for none.
func earliest(a, b time.Time) time.Time {
	switch {
	case a.IsZero():
		return b
	case b.IsZero():
		return a
	case b.Before(a):
		return b
	}

	return a
}

// sleep waits for the system's events as a loop on demand: forever,
// until wait is over, or not at all. The frame before is shown first,
// since the loop would show it only as the next frame begins.
func (d *driver) sleep(wait time.Duration, forever bool) {
	d.swapPending()
	switch {
	case forever:
		glfw.WaitEvents()
	case wait > 0:
		glfw.WaitEventsTimeout(wait.Seconds())
	default:
		glfw.PollEvents()
	}
}
