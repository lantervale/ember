package ios

import (
	"time"

	"github.com/lantervale/ember/platform"
)

// demand decides, at each refresh of the screen, whether the window's frame is run: always,
// or for a window with platform.FramesOnDemand only when there is something new to show.
type demand struct {
	win *platform.Window
	// left is how many frames what the system said still takes: the one that reads it, and
	// the one after, which shows what the first one's scripts changed.
	left int
	// at is the earliest time a frame was asked for, zero for none.
	at time.Time
}

// heard notes that the system said something: a touch, a key, another size, the front.
func (d *demand) heard() { d.left = 2 }

// due reports whether a frame is run now, waiting being whether something else waits for one.
func (d *demand) due(now time.Time, waiting bool) bool {
	if !d.win.FramesOnDemand() {
		return true
	}

	asked, at := d.win.TakeFrameRequest()
	if d.at.IsZero() || !at.IsZero() && at.Before(d.at) {
		d.at = at
	}
	reached := !d.at.IsZero() && !now.Before(d.at)
	if !asked && !waiting && !reached && d.left == 0 {
		return false
	}

	d.at = time.Time{}
	d.left = max(d.left-1, 0)

	return true
}

// untilWoken is how long to wait for a frame that no time was asked for.
const untilWoken = -time.Second

// wait is how long until the frame asked for a later time, untilWoken without one.
func (d *demand) wait(now time.Time) time.Duration {
	if d.at.IsZero() {
		return untilWoken
	}

	return max(d.at.Sub(now), 0)
}
