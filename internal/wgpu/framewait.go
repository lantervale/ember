//go:build !js

package wgpu

/*
#include "callbacks.h"
*/
import "C"

import (
	"fmt"
	"io"
	"os"
	"time"
)

// frameTimeout is how long a frame waits for one before it. A GPU that takes longer has stopped
// answering, as a software one did once for half an hour (#1337): the program goes on then, and
// says so. Until it answers again the next frames wait silentTimeout, so that the program can
// still be worked and closed.
const (
	frameTimeout  = 10 * time.Second
	silentTimeout = 100 * time.Millisecond
)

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
	empty := mark.done == 0 && d.pollOnce() // the look itself may bring the callback
	if mark.done == 0 && !empty {
		return false
	}
	letGo(mark)

	return true
}

// letGo frees mark, unless its callback is still to come, which it is then left for.
func letGo(mark *C.ember_wait) {
	if mark.done != 0 {
		freeWait(mark)
	}
}

// waitForFrame waits until the GPU is done up to mark. It never blocks in the library, which
// has no end to give such a wait: it looks, and rests.
func (d *Device) waitForFrame(mark *C.ember_wait) {
	empty := false
	wait := readWait{
		what: "a frame",
		done: func() bool { return mark.done != 0 || empty },
		poll: func() bool {
			empty = d.pollOnce()

			return empty
		},
		said:  lastErrorText,
		now:   time.Now,
		pause: func() { time.Sleep(framePollPause) },
	}
	d.silence.hold(wait, os.Stderr)
	letGo(mark)
}

// silence is whether the GPU stopped answering the frames.
type silence struct{ on bool }

// hold waits as wait does, for as long as the GPU deserves, and says on out when it falls silent.
func (s *silence) hold(wait readWait, out io.Writer) {
	wait.timeout = frameTimeout
	if s.on {
		wait.timeout = silentTimeout
	}

	err := wait.await()
	if err != nil && !s.on {
		_, _ = fmt.Fprintf(out, "%v; the program goes on\n", err)
	}
	s.on = err != nil
}
