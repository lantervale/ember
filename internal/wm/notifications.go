package wm

import (
	"math"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// notices emits what the system said of the World's notifiers as a frame
// begins: their permission when it changed, and the clicks on their
// notifications.
type notices struct {
	notifiers world.Group[platform.Notifying]
}

func (*notices) Phase() world.Phase { return world.PreUpdate }
func (*notices) Priority() int      { return math.MaxInt - 1 }

func (s *notices) Update(f world.Frame) {
	for e := range s.notifiers.All() {
		n := e.GetNotifier()

		if p, changed := n.TakePermission(); changed {
			world.Emit(f.World, platform.NotifyPermissionChanged{Permission: p})
		}

		for _, id := range n.TakeClicks() {
			world.Emit(f.World, platform.NotificationClicked{ID: id})
		}
	}
}
