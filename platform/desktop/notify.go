package desktop

import (
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// notifySystem is the system's notifications: started once a notifier is
// in the World, asked for the user's permission, given notifications to
// show, and read for its answer and the clicks since last read.
type notifySystem interface {
	start()
	ask()
	post(note platform.Notification)
	answer() platform.NotifyPermission
	takeClicks() []string
}

// notifications shows the World's notifiers' notifications in the
// system's, and tells them what it answers.
type notifications struct {
	notifiers world.Group[platform.Notifying]
	system    notifySystem
	started   bool
}

// sync, as a frame begins, starts the system's notifications for the
// first notifier, asks for the permission, shows what the notifiers asked
// and tells them the answer and the clicks. A capture or a hidden run
// asks and shows nothing, so it plays the same on any machine, and drops
// what it is asked.
func (n *notifications) sync(scripted bool) {
	if n.notifiers.Len() == 0 {
		return
	}

	if scripted {
		for e := range n.notifiers.All() {
			e.GetNotifier().TakeAsk()
			e.GetNotifier().TakeNotifications()
		}

		return
	}

	if !n.started {
		n.system.start()
		n.started = true
	}

	permission := n.system.answer()
	clicks := n.system.takeClicks()

	for e := range n.notifiers.All() {
		notifier := e.GetNotifier()

		if notifier.TakeAsk() {
			n.system.ask()
		}

		for _, note := range notifier.TakeNotifications() {
			if permission != platform.NotifyUnavailable && permission != platform.NotifyDenied {
				n.system.post(note)
			}
		}

		notifier.SyncPermission(permission)

		for _, id := range clicks {
			notifier.SyncClicked(id)
		}
	}
}
