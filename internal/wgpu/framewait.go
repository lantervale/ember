//go:build !js

package wgpu

/*
#include "callbacks.h"
*/
import "C"

import (
	"fmt"
	"os"
	"time"
)

// frameTimeout is how long a frame waits for one before it. A GPU that takes longer has stopped
// answering, as a software one did once for half an hour (#1337): the program goes on then, and
// says so.
const frameTimeout = 10 * time.Second

// framePollPause is how long that wait rests between two looks at the device.
const framePollPause = 100 * time.Microsecond

// markFrame marks what was sent to the GPU so far.
func (d *Device) markFrame() *C.ember_wait {
	mark := newWait()
	C.ember_work_done(d.q, mark)

	return mark
}

// frameDone looks whether the GPU is done up to mark, which it lets go of then.
func (d *Device) frameDone(mark *C.ember_wait) bool {
	if mark.done == 0 && !d.pollOnce() {
		return false
	}

	// A mark whose callback is still to come is left for it.
	if mark.done != 0 {
		freeWait(mark)
	}

	return true
}

// waitForFrame waits until the GPU is done up to mark. It never blocks in the library, which
// has no end to give such a wait: it looks, and rests.
func (d *Device) waitForFrame(mark *C.ember_wait) {
	empty := false
	wait := readWait{
		done: func() bool { return mark.done != 0 || empty },
		poll: func() bool {
			empty = d.pollOnce()

			return empty
		},
		said:    lastErrorText,
		timeout: frameTimeout,
		now:     time.Now,
		pause:   func() { time.Sleep(framePollPause) },
	}
	err := wait.await()

	// A mark whose callback is still to come is left for it.
	if mark.done != 0 {
		freeWait(mark)
	}
	if err != nil && !d.unanswered {
		d.unanswered = true
		fmt.Fprintf(os.Stderr, "wgpu: the GPU did not finish a frame in %s; the program goes on\n", frameTimeout)
	}
}
