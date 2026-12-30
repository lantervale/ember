package wgpu

import "time"

const (
	// framesUnderWay is how many frames may be with the GPU at once: the one it draws, one ready
	// for it, and the one being made. More draw nothing faster, show later, and hold their
	// buffers, commands and textures meanwhile (#2077).
	framesUnderWay = 3
	// tinyFrames is how many may be, one more after each frame that the GPU was done with before
	// it was lasting old. It draws such frames faster than a wait for one can end, so that
	// waiting for each has it rest.
	tinyFrames = 12
	lasting    = 4 * time.Millisecond
)

// underWay bounds the frames sent to the GPU and not done. An M is a mark in what was sent.
type underWay[M any] struct {
	// mark marks all that was sent so far; done looks whether the GPU is done up to a mark, and
	// wait waits until it is.
	mark func() M
	done func(M) bool
	wait func(M)
	now  func() time.Time
	// ends are the frames under way, oldest first; sending is set once the frame being made sent
	// something.
	ends    []frameEnd[M]
	sending bool
	// extra is how many more than framesUnderWay may be under way.
	extra int
}

// frameEnd is the end of what a frame sent, and when it was sent.
type frameEnd[M any] struct {
	mark M
	at   time.Time
}

// sent notes that the frame being made sent something to the GPU.
func (u *underWay[M]) sent() { u.sending = true }

// begin begins a frame: the one before is under way now, and where that makes too many, it waits
// for the oldest to be done.
func (u *underWay[M]) begin() {
	if u.sending {
		u.ends = append(u.ends, frameEnd[M]{mark: u.mark(), at: u.now()})
		u.sending = false
	}

	for len(u.ends) >= framesUnderWay && u.done(u.ends[0].mark) {
		u.drop()
	}
	for u.tooMany() {
		u.wait(u.ends[0].mark)
		u.drop()
	}
}

// tooMany reports whether another frame would queue.
func (u *underWay[M]) tooMany() bool {
	if len(u.ends) < framesUnderWay {
		return false
	}

	return len(u.ends) >= framesUnderWay+u.extra || u.age() >= lasting
}

// age is how long ago the oldest frame under way was sent.
func (u *underWay[M]) age() time.Duration { return u.now().Sub(u.ends[0].at) }

// drop forgets the oldest frame, which is done, and learns from it how many may be under way.
func (u *underWay[M]) drop() {
	u.extra = min(u.extra+1, tinyFrames-framesUnderWay)
	if u.age() >= lasting {
		u.extra = 0
	}

	u.ends = append(u.ends[:0], u.ends[1:]...)
}
