package ui

import (
	"fmt"
	"math"
	"os"
	"sync"
	"time"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
)

// frameAsker is how a Document asks its window for the frames it needs,
// where the window draws on demand (platform.FramesOnDemand): what lands
// off the frame asks from its goroutine, so a mutex guards the window.
type frameAsker struct {
	mu  sync.Mutex
	win *platform.Window
	// owed is whether a frame was asked for before there was a window.
	owed bool
}

// follow keeps the window the Document is drawn in, and asks it for the
// frame that something asked for before.
func (f *frameAsker) follow(win *platform.Window) {
	f.mu.Lock()
	f.win = win
	owed := f.owed && win != nil
	if owed {
		f.owed = false
	}
	f.mu.Unlock()

	if owed {
		win.RequestFrame()
	}
}

// ask asks the window for a frame as soon as the loop can run one, once
// the Document has a window: it gets its own at the end of its first
// frame. Safe from any goroutine.
func (f *frameAsker) ask() {
	f.mu.Lock()
	win := f.win
	f.owed = f.owed || win == nil
	f.mu.Unlock()

	if win != nil {
		win.RequestFrame()
	}
}

// askFrames asks the window for the next frame when this one leaves
// something moving: a transition or an animation, stepped or just
// started, a scroll gliding or a wheel gesture settling, a drag
// scrolling what it selects, a picture playing, a live part drawn
// each frame, a repaint or a canvas invalidated for the next frame; a
// caret alone asks for its next blink.
// An iframe asks nothing: the Document in it asks for its own.
func (d *Document) askFrames(c *twod.Canvas) {
	win := c.Window()
	d.asker.follow(win)
	if win == nil {
		return
	}
	blink, move := d.replay.live.NeedsFrames()
	why := ""
	switch {
	case d.replay.animating, d.trans.Active():
		why = "a transition or an animation"
	case d.replay.glided, d.replay.slid, d.scrollsSettling():
		why = "a scroll"
	case d.replay.dragged:
		why = "a drag's scroll"
	case d.playsPictures():
		why = "a playing picture"
	case d.replay.repaint, d.replay.invalidated:
		why = "a repaint"
	case move:
		why = "a live part"
	case blink:
		win.RequestFrameAt(d.nextBlink())
		return
	}
	if why == "" {
		return
	}
	traceAsk(why)
	win.RequestFrame()
}

// traceAsk prints, under EMBER_TRACE_WAKES, why the Document asks for the
// next frame.
func traceAsk(why string) {
	if os.Getenv("EMBER_TRACE_WAKES") != "" {
		fmt.Fprintln(os.Stderr, "ui asks for a frame:", why)
	}
}

// scrollsSettling reports whether a scroller glides or waits for a
// wheel gesture to settle, which takes frames with no input.
func (d *Document) scrollsSettling() bool {
	for _, s := range d.scrollers {
		if s.wheeling || s.glide != nil {
			return true
		}
	}

	return false
}

// playsPictures reports whether an animated picture the last paint drew
// is playing.
func (d *Document) playsPictures() bool {
	if d.playedAs == PlayNever {
		return false
	}

	for _, p := range d.playing {
		if p.shown && !p.done && p.start >= 0 {
			return true
		}
	}

	return false
}

// nextBlink is when the caret next lights or goes out: at the next half
// second of the Document's clock (paint.drawCaret).
func (d *Document) nextBlink() time.Time {
	halves := math.Floor(float64(d.clock)*2) + 1
	until := halves/2 - float64(d.clock)

	return time.Now().Add(time.Duration(until * float64(time.Second)))
}
