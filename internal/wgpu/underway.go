package wgpu

// framesUnderWay is how many frames may be with the GPU at once: the one it draws, one ready for
// it, and the one being made. With two the GPU rests each time the wait ends late, and a program
// ran 2.6 times slower; more draw nothing faster, show later, and hold their buffers, commands
// and textures meanwhile (#2077).
const framesUnderWay = 3

// underWay bounds the frames sent to the GPU and not done. S is what names a submission, which
// wait waits for, and for all that was sent before it.
type underWay[S any] struct {
	wait func(S)
	// ends are the last submissions of the frames under way, oldest first, and last is that of
	// the frame being made, set once it sent one.
	ends []S
	last S
	set  bool
}

// sent notes a submission of the frame being made.
func (u *underWay[S]) sent(submission S) { u.last, u.set = submission, true }

// begin begins a frame: the one before is under way now, and where that makes too many, it waits
// for the oldest to be done.
func (u *underWay[S]) begin() {
	if u.set {
		u.ends = append(u.ends, u.last)
		u.set = false
	}

	for len(u.ends) >= framesUnderWay {
		u.wait(u.ends[0])
		u.ends = append(u.ends[:0], u.ends[1:]...)
	}
}
