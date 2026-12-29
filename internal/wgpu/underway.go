package wgpu

// framesUnderWay is how many frames may be with the GPU at once: the one it draws, one ready for
// it, and the one being made. With two the GPU rests each time the wait ends late, and programs
// ran a third slower; more draw nothing faster, show later, and hold their buffers, commands and
// textures meanwhile (#2077).
const framesUnderWay = 3

// underWay bounds the frames sent to the GPU and not done. An M is a mark in what was sent.
type underWay[M any] struct {
	// mark marks all that was sent so far, and wait waits until the GPU is done up to a mark.
	mark func() M
	wait func(M)
	// ends mark the frames under way, oldest first; sending is set once the frame being made
	// sent something.
	ends    []M
	sending bool
}

// sent notes that the frame being made sent something to the GPU.
func (u *underWay[M]) sent() { u.sending = true }

// begin begins a frame: the one before is under way now, and where that makes too many, it waits
// for the oldest to be done.
func (u *underWay[M]) begin() {
	if u.sending {
		u.ends = append(u.ends, u.mark())
		u.sending = false
	}

	for len(u.ends) >= framesUnderWay {
		u.wait(u.ends[0])
		u.ends = append(u.ends[:0], u.ends[1:]...)
	}
}
