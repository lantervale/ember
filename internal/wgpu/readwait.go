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
}

func (w readWait) await() error {
	start := w.now()
	for {
		queueEmpty := w.poll()
		if w.done() {
			return nil
		}
		if w.timeout > 0 && w.now().Sub(start) >= w.timeout {
			return w.gaveNoAnswer(queueEmpty)
		}
		w.pause()
	}
}

func (w readWait) gaveNoAnswer(queueEmpty bool) error {
	queue := "the queue still had work"
	if queueEmpty {
		queue = "the queue was empty"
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
