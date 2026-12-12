package wm

import (
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// pointersLost emits a PointerUnlocked for each window of w whose locked
// pointer the system took back since it last ran.
func pointersLost(w *world.World) {
	for _, e := range of(w).open {
		win := e.GetWindow()
		if !win.TakePointerLost() {
			continue
		}
		unlocked := platform.PointerUnlocked{Window: win}
		world.Emit(w, unlocked)
	}
}
