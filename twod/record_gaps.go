package twod

import "github.com/lantervale/ember/internal/draw"

// Gap is a range of what a Canvas drew, from one Mark to a later one,
// that a recording leaves out: something drawn anew each frame in its
// place, between what was drawn before and after it.
type Gap struct{ From, To Mark }

// KeepAround keeps what u drew since m in r as Keep does, but for gaps,
// in drawing order, and reports whether ReplayAround can draw it again.
func (u *Canvas) KeepAround(m Mark, gaps []Gap, r *Recording) bool {
	return u.KeepBetween(m, u.Mark(), gaps, r)
}

// KeepBetween is KeepAround for what u drew from one mark to a later one:
// a range of a drawing that is itself a gap of another, kept round its own
// gaps (decision 0286). The state at to must be the one at from; each
// part keeps the pictures it drew.
func (u *Canvas) KeepBetween(from, to Mark, gaps []Gap, r *Recording) bool {
	r.gapped = true
	r.passes = r.passes[:0]
	if !draw.SameStates(from.m, to.m) {
		r.parts = r.parts[:0]
		return false
	}
	n := len(gaps) + 1
	if cap(r.parts) < n {
		r.parts = append(r.parts[:cap(r.parts)], make([]Recording, n-cap(r.parts))...)
	}
	r.parts = r.parts[:n]
	start := from
	for i := range n {
		end := to
		if i < len(gaps) {
			end = gaps[i].From
		}
		if !u.keepRange(start, end, &r.parts[i]) {
			r.parts = r.parts[:0]
			return false
		}
		if i < len(gaps) {
			start = gaps[i].To
		}
	}
	return true
}

// ReplayAround draws r, kept by KeepAround, again, calling fill to draw
// gap number i in its place, and reports whether it did: not when r
// holds nothing replayable, u's transform, modulate, blend or clip are
// not what they were when r was recorded, or a fill left them otherwise
// than it found them, which takes back what the replay drew.
func (u *Canvas) ReplayAround(r *Recording, fill func(gap int)) bool {
	return u.ReplayAroundAt(r, Placing{}, fill)
}
