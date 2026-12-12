package desktop

import (
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// awakeSystem keeps the display from sleeping for a reason, and gives it
// back.
type awakeSystem interface {
	hold(reason string)
	release()
}

// wakefulness keeps the display awake while the World holds a KeepAwake
// and has a window.
type wakefulness struct {
	requests world.Group[platform.Awakening]
	system   awakeSystem
	holding  bool
	reason   string
}

// sync, as a frame begins, holds the display for the first held request's
// reason, or gives it back when none is held or no window is left. A
// capture or a hidden run asks nothing.
func (a *wakefulness) sync(scripted, windowed bool) {
	reason, want := a.wanted()
	want = want && windowed && !scripted

	if a.holding && (!want || reason != a.reason) {
		a.system.release()
		a.holding = false
	}

	if want && !a.holding {
		a.system.hold(reason)
		a.holding = true
		a.reason = reason
	}
}

// wanted is the reason of the first held request, and whether there is
// one.
func (a *wakefulness) wanted() (string, bool) {
	for e := range a.requests.All() {
		r := e.GetKeepAwake()
		if r.Held() {
			return r.Reason(), true
		}
	}

	return "", false
}
