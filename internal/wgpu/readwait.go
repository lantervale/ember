//go:build !js

package wgpu

import (
	"fmt"
	"os"
	"time"
)

// readTimeoutEnv bounds how long one read-back waits for the GPU: a
// duration such as 30s, a minute unless set, 0 for no bound. Under a
// software adapter a read-back once waited thirty minutes, the test's
// whole budget, in silence (#1337); a bounded wait says why in a minute.
const readTimeoutEnv = "EMBER_READ_TIMEOUT"

const defaultReadTimeout = time.Minute

// readPollPause is how long a read-back's wait rests between two polls of
// the device.
const readPollPause = time.Millisecond

// readTimeout is readTimeoutEnv's value, or the default.
func readTimeout() time.Duration {
	return readTimeoutFrom(os.Getenv(readTimeoutEnv))
}

func readTimeoutFrom(env string) time.Duration {
	if env == "" {
		return defaultReadTimeout
	}
	told, err := time.ParseDuration(env)
	if err != nil || told < 0 {
		return defaultReadTimeout
	}

	return told
}

// readWait is a wait for the GPU, a read-back's or a frame's: done says its
// callback ran, poll polls the device once without blocking and says whether its
// queue is empty, said is what the device reported since. The wait ends
// when done, or after timeout (0: never) with an error naming what was waited
// for and the device's state.
type readWait struct {
	what    string
	done    func() bool
	poll    func() bool
	said    func() string
	timeout time.Duration
	now     func() time.Time
	pause   func()
	// push, where it is set, waits for the device in the library, for a callback that no poll
	// brings though the queue is said to be empty: under WARP it is said so, and the library
	// still waits for longer than ten seconds (#1337). It may take what is left of the wait, and
	// reports whether the library came back.
	push func(left time.Duration) bool
}

func (w readWait) await() error {
	start := w.now()
	pushed, back := false, false
	for {
		queueEmpty := w.poll()
		if w.done() {
			return nil
		}
		spent := w.now().Sub(start)
		if w.timeout > 0 && spent >= w.timeout {
			return w.gaveNoAnswer(queueEmpty, pushed, back)
		}
		if queueEmpty && !pushed && w.push != nil {
			pushed = true
			back = w.push(w.timeout - spent)

			continue
		}
		w.pause()
	}
}

// within runs work on a goroutine of its own and waits for it, for as long as limit (0: without
// end): the library's own wait has none, and stood once for half an hour. It reports whether
// work ended.
func within(limit time.Duration, work func()) bool {
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		work()
	}()

	if limit <= 0 {
		<-finished

		return true
	}
	select {
	case <-finished:
		return true
	case <-time.After(limit):
		return false
	}
}

func (w readWait) gaveNoAnswer(queueEmpty, pushed, back bool) error {
	queue := "the queue still had work"
	if queueEmpty {
		queue = "the queue was empty"
	}
	switch {
	case pushed && back:
		queue += ", the library's own wait came back without it"
	case pushed:
		queue += ", the library's own wait did not come back"
	}
	reported := w.said()
	if reported == "" {
		reported = "the device reported nothing"
	}

	return fmt.Errorf(
		"wgpu: %s: the GPU gave no answer in %s: %s, its callback was still to come, %s",
		w.what, w.timeout, queue, reported,
	)
}
