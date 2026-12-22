package wm

import (
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// answers emits a DialogAnswered for each dialog answered over a window
// of w since it last ran, the windows oldest first, each one's dialogs in
// the order they were asked, then a PopUpMenuClosed for each menu popped
// up over it that closed, once the chosen item's action has run.
func answers(w *world.World) {
	for _, e := range of(w).open {
		win := e.GetWindow()
		for _, d := range win.TakeAnswered() {
			answered := platform.DialogAnswered{
				Window: win,
				Dialog: d,
				Paths:  d.Paths(),
			}
			world.Emit(w, answered)
		}
		for _, p := range win.TakeClosedPopUps() {
			chosen := p.Chosen()
			if chosen != nil {
				chosen.Activate()
			}
			closed := platform.PopUpMenuClosed{
				Window: win,
				Item:   chosen,
			}
			world.Emit(w, closed)
		}
	}
}
