// Notifications: a platform.Notifier is an entity, and Notify shows a
// notification of the system as the next frame begins. The first one asks
// the user's permission. The World emits the system's answer and the
// clicks on the program's notifications, which the page shows.
//
// macOS shows them only for a program in an app bundle: run by go run, it
// says it cannot notify. task package makes the bundle.
//
//	go run ./examples/13-notifications
//	task package PKG=./examples/13-notifications NAME=notifications
package main

import (
	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

func main() {
	win := platform.NewWindow(
		platform.Title("ember · notifications"),
		platform.Size(640, 360),
		platform.FixedSize(),
	)
	notes := platform.NewNotifier()
	doc, forge := forgePage(notes)
	win.Add(doc)

	ember.New().
		AddEntities(win, notes).
		On(world.Update, "forge", forge.Update).
		MustRun()
}
