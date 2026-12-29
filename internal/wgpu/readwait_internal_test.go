//go:build !js

package wgpu

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ticking is a clock that moves step at each pause.
type ticking struct {
	now    time.Time
	step   time.Duration
	pauses int
}

func (c *ticking) time() time.Time {
	return c.now
}

func (c *ticking) pause() {
	c.pauses++
	c.now = c.now.Add(c.step)
}

func answering(after int) func() bool {
	polls := 0

	return func() bool {
		polls++

		return polls >= after
	}
}

func TestAReadBackThatComesBackEndsTheWait(t *testing.T) {
	clock := &ticking{step: time.Millisecond}
	done := answering(3)
	w := readWait{
		done:    done,
		poll:    func() bool { return false },
		said:    func() string { return "" },
		timeout: time.Minute,
		now:     clock.time,
		pause:   clock.pause,
	}

	require.NoError(t, w.await())
	assert.Equal(t, 2, clock.pauses)
}

func TestAReadBackTheGPUNeverAnswersEndsWithTheDevicesState(t *testing.T) {
	clock := &ticking{step: 10 * time.Second}
	w := readWait{
		what:    "read back",
		done:    func() bool { return false },
		poll:    func() bool { return false },
		said:    func() string { return "Validation error: the buffer is too small" },
		timeout: time.Minute,
		now:     clock.time,
		pause:   clock.pause,
	}

	err := w.await()

	require.Error(t, err)
	assert.Equal(t, 6, clock.pauses)
	assert.Contains(t, err.Error(), "wgpu: read back: the GPU gave no answer in 1m0s")
	assert.Contains(t, err.Error(), "the queue still had work")
	assert.Contains(t, err.Error(), "its callback was still to come")
	assert.Contains(t, err.Error(), "Validation error: the buffer is too small")
}

func TestAnEmptyQueueAndASilentDeviceAreSaidSo(t *testing.T) {
	clock := &ticking{step: time.Minute}
	w := readWait{
		done:    func() bool { return false },
		poll:    func() bool { return true },
		said:    func() string { return "" },
		timeout: time.Minute,
		now:     clock.time,
		pause:   clock.pause,
	}

	err := w.await()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "the queue was empty")
	assert.Contains(t, err.Error(), "the device reported nothing")
}

// A callback that no poll brings comes once the library waits for the device itself, which is
// asked for once, and only when nothing is left to wait for.
func TestALostCallbackIsPushedOnceTheQueueIsEmpty(t *testing.T) {
	clock := &ticking{step: time.Second}
	emptied := answering(4)
	came := false
	var pushes []time.Duration
	w := readWait{
		what:    "read back",
		done:    func() bool { return came },
		poll:    emptied,
		said:    func() string { return "" },
		timeout: time.Minute,
		now:     clock.time,
		pause:   clock.pause,
		push: func(left time.Duration) bool {
			pushes = append(pushes, left)
			came = true

			return true
		},
	}

	require.NoError(t, w.await())
	assert.Equal(t, []time.Duration{57 * time.Second}, pushes)
}

func TestAPushThatBringsNothingIsSaid(t *testing.T) {
	for back, want := range map[bool]string{
		true:  "came back without it",
		false: "did not come back",
	} {
		clock := &ticking{step: time.Minute}
		w := readWait{
			what:    "read back",
			done:    func() bool { return false },
			poll:    func() bool { return true },
			said:    func() string { return "" },
			timeout: time.Minute,
			now:     clock.time,
			pause:   clock.pause,
			push:    func(time.Duration) bool { return back },
		}

		assert.ErrorContains(t, w.await(), want)
	}
}

func TestAPushThatHangsEndsWithTheWait(t *testing.T) {
	hangs := make(chan struct{})
	defer close(hangs)

	assert.False(t, within(20*time.Millisecond, func() { <-hangs }))
	assert.True(t, within(time.Minute, func() {}))
}

func TestNoTimeoutWaitsWithoutBound(t *testing.T) {
	clock := &ticking{step: time.Hour}
	w := readWait{
		done:    answering(50),
		poll:    func() bool { return false },
		said:    func() string { return "" },
		timeout: 0,
		now:     clock.time,
		pause:   clock.pause,
	}

	require.NoError(t, w.await())
	assert.Equal(t, 49, clock.pauses)
}

func TestTheReadTimeoutIsAMinuteUnlessTheEnvironmentSaysOtherwise(t *testing.T) {
	assert.Equal(t, time.Minute, readTimeoutFrom(""))
	assert.Equal(t, 5*time.Second, readTimeoutFrom("5s"))
	assert.Equal(t, time.Duration(0), readTimeoutFrom("0"))
	assert.Equal(t, time.Minute, readTimeoutFrom("soon"))
	assert.Equal(t, time.Minute, readTimeoutFrom("-3s"))
}
