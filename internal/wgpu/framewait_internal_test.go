//go:build !js

package wgpu

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestAGPUThatFallsSilentHoldsTheProgramOnce has frames wait for a GPU that stops answering, and
// answers again.
func TestAGPUThatFallsSilentHoldsTheProgramOnce(t *testing.T) {
	clock := &ticking{step: 10 * time.Millisecond}
	answers := false
	wait := readWait{
		what:  "a frame",
		done:  func() bool { return answers },
		poll:  func() bool { return false },
		said:  func() string { return "the device was lost" },
		now:   clock.time,
		pause: clock.pause,
	}
	var out strings.Builder
	var gpu silence
	held := func() time.Duration {
		before := clock.now
		gpu.hold(wait, &out)

		return clock.now.Sub(before)
	}

	assert.Equal(t, frameTimeout, held())
	assert.Equal(t, silentTimeout, held())
	assert.Equal(t, silentTimeout, held())
	assert.Equal(t, 1, strings.Count(out.String(), "\n"), "it is said once")
	assert.Contains(t, out.String(), "a frame: the GPU gave no answer in 10s")
	assert.Contains(t, out.String(), "the device was lost")

	answers = true
	assert.Zero(t, held())

	answers = false
	assert.Equal(t, frameTimeout, held(), "it had answered since")
}
