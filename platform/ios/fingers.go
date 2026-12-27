package ios

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
)

// fingers turns the screen's touches, by the system's own key for each, into the
// window's: small IDs, and the pointer following the first finger down.
type fingers struct {
	in   *input.State
	ids  map[uintptr]int
	last int
	// pointer is the finger the pointer follows, 0 when it follows none.
	pointer int
	// gone is whether the pointer's finger lifted since the last frame.
	gone bool
	// unseen is whether no frame has seen the pointer's finger down yet.
	unseen bool
}

func newFingers(in *input.State) *fingers {
	return &fingers{in: in, ids: map[uintptr]int{}}
}

func (f *fingers) down(key uintptr, at geom.Vec2) {
	f.last++
	id := f.last
	f.ids[key] = id
	f.in.AddTouch(id, input.Touchscreen, at)

	if f.pointer != 0 {
		return
	}
	f.pointer = id
	f.gone = false
	f.unseen = true
	f.in.SetMouse(at)
	f.in.SetMouseButton(input.MouseLeft, true)
}

func (f *fingers) move(key uintptr, at geom.Vec2) {
	id, known := f.ids[key]
	if !known {
		return
	}

	f.in.MoveTouch(id, at)
	if id == f.pointer {
		f.in.SetMouse(at)
	}
}

func (f *fingers) up(key uintptr, at geom.Vec2) {
	id, known := f.ids[key]
	if !known {
		return
	}

	f.move(key, at)
	f.lift(key, id)
}

// cancel lifts a finger the system took for itself, for another app opened over it: the pointer's
// press is cancelled, so nothing is clicked.
func (f *fingers) cancel(key uintptr) {
	id, known := f.ids[key]
	if !known {
		return
	}

	if id == f.pointer {
		inputfeed.Of(f.in).CancelPress()
	}
	f.lift(key, id)
}

func (f *fingers) lift(key uintptr, id int) {
	delete(f.ids, key)
	f.in.EndTouch(id)

	if id != f.pointer {
		return
	}
	f.pointer = 0
	f.gone = true
	f.in.SetMouseButton(input.MouseLeft, false)
}

// frameSeen has the pointer leave the window once a frame has seen its finger lift: no
// finger hovers. A tap shorter than a frame is seen down first, and lifted a frame later.
func (f *fingers) frameSeen() {
	if f.unseen {
		f.unseen = false
		return
	}

	if f.gone {
		f.in.SetPointerInside(false)
	}
	f.gone = false
}
