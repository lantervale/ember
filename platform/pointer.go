package platform

import "github.com/lantervale/ember/internal/inputfeed"

// PointerLocker is a backend that locks the pointer.
type PointerLocker interface {
	// LockPointer hides the pointer and holds it in the window, its
	// movement reported past any edge, raw where the system gives it; off,
	// it shows the pointer again where it was when locked.
	LockPointer(on bool)
}

// PointerUnlocked is emitted, as a frame begins, when the system has taken
// a locked pointer back: the window lost the focus, as the user switched
// to another program. A pointer the program unlocks itself emits nothing.
type PointerUnlocked struct {
	Window *Window
}

// LockPointer hides the pointer and holds it in the window: its movement,
// read with the input's MouseDelta, goes on past the window's and the
// screen's edges, and the ui sees no pointer. For a camera turned by the
// mouse. Only a focused window locks; where the system cannot lock, the
// pointer stays free. Without a backend, as in a test, the window reads as
// locked.
func (w *Window) LockPointer() {
	if w.pointerLocked || !w.focused {
		return
	}
	if w.backend != nil {
		locker, ok := w.backend.(PointerLocker)
		if !ok {
			return
		}
		locker.LockPointer(true)
	}
	w.setPointerLocked(true)
}

// UnlockPointer gives the pointer back, where it was when locked: the
// program calls it on Escape, or as a menu opens.
func (w *Window) UnlockPointer() {
	if !w.pointerLocked {
		return
	}
	if locker, ok := w.backend.(PointerLocker); ok {
		locker.LockPointer(false)
	}
	w.setPointerLocked(false)
}

// PointerLocked reports whether the window holds the pointer.
func (w *Window) PointerLocked() bool { return w.pointerLocked }

// TakePointerLost returns and clears whether the system took a locked
// pointer back since it was last called. Called by the World's windows.
func (w *Window) TakePointerLost() bool {
	lost := w.pointerLost
	w.pointerLost = false
	return lost
}

// keepPointer gives a locked pointer back once the window has lost the
// focus, noting it for PointerUnlocked.
func (w *Window) keepPointer() {
	if w.focused || !w.pointerLocked {
		return
	}
	w.UnlockPointer()
	w.pointerLost = true
}

func (w *Window) setPointerLocked(on bool) {
	w.pointerLocked = on
	inputfeed.Of(w.input).SetPointerLocked(on)
}
