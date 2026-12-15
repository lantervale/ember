package platform

import (
	"sync"
	"time"
)

// FramesOnDemand has the loop sleep while the window has nothing new to
// show: it wakes for an input event, and for what asks for a frame with
// RequestFrame or RequestFrameAt, a running animation, a timer, a
// picture that landed, a Document that changed. A page at rest then
// costs nothing. The loop sleeps only once every open window draws on
// demand; a capture draws every frame, its scripts playing by frame. A
// game keeps the continuous loop by not asking.
func FramesOnDemand() Option { return func(o *options) { o.onDemand = true } }

// Waker is a backend that wakes a sleeping loop, from any goroutine.
type Waker interface {
	Wake()
}

// frameAsks is what a window was asked for since the loop last took it:
// a frame as soon as the loop can run one, and the earliest time a frame
// is wanted at. Anything may ask from any goroutine, so a mutex guards it.
type frameAsks struct {
	mu    sync.Mutex
	now   bool
	at    time.Time
	waker Waker
	// sleeping is whether the loop sleeps, or is about to: only then does
	// a request wake it. One made while a frame runs is taken as the next
	// sleep is decided, and an event posted for it would end that sleep
	// at once.
	sleeping bool
}

// FramesOnDemand reports whether the loop sleeps while the window has
// nothing new to show.
func (w *Window) FramesOnDemand() bool { return w.opts.onDemand }

// SetFramesOnDemand has the loop sleep while the window has nothing new
// to show, or draw every frame again.
func (w *Window) SetFramesOnDemand(on bool) { w.opts.onDemand = on }

// RequestFrame asks for a frame as soon as the loop can run one: what
// changed the window's content off the frame, a picture decoded, a
// download finished, calls it. Safe from any goroutine.
func (w *Window) RequestFrame() {
	w.asks.mu.Lock()
	w.asks.now = true
	waker := w.wakerIfSleeping()
	w.asks.mu.Unlock()

	wake(waker)
}

// RequestFrameAt asks for a frame at t at the latest: a caret asks for
// its next blink. The earliest time asked for is kept. Safe from any
// goroutine.
func (w *Window) RequestFrameAt(t time.Time) {
	w.asks.mu.Lock()
	if w.asks.at.IsZero() || t.Before(w.asks.at) {
		w.asks.at = t
	}
	waker := w.wakerIfSleeping()
	w.asks.mu.Unlock()

	wake(waker)
}

// wakerIfSleeping is the backend to wake for a request, nil while the
// loop is awake. Called with the mutex held.
func (w *Window) wakerIfSleeping() Waker {
	if !w.asks.sleeping {
		return nil
	}

	return w.asks.waker
}

// LoopSleeps tells the window that the loop is about to sleep, before
// it takes the requests, or awake again after: a request wakes the
// backend only in between. Called by the backend.
func (w *Window) LoopSleeps(on bool) {
	w.asks.mu.Lock()
	w.asks.sleeping = on
	w.asks.mu.Unlock()
}

// TakeFrameRequest returns and clears what was asked since it was last
// called: whether a frame is wanted at once, and the earliest time one is
// wanted at, zero for none. Called by the backend as it decides how long
// to sleep.
func (w *Window) TakeFrameRequest() (bool, time.Time) {
	w.asks.mu.Lock()
	defer w.asks.mu.Unlock()

	now, at := w.asks.now, w.asks.at
	w.asks.now, w.asks.at = false, time.Time{}

	return now, at
}

// setWaker keeps the backend that wakes the loop, nil for one that
// cannot.
func (w *Window) setWaker(b Backend) {
	waker, _ := b.(Waker)

	w.asks.mu.Lock()
	w.asks.waker = waker
	w.asks.mu.Unlock()
}

func wake(waker Waker) {
	if waker != nil {
		waker.Wake()
	}
}
