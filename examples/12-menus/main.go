// Menus: a notes window's own menus, described once with platform/menu.
// On macOS they show in the top bar, past the program's menu; elsewhere
// kit.MenuBarOf draws the same menus at the top of the window. File's New
// empties the note and Save is greyed out until the note changes; Edit
// holds the standard items and the program's Find; View's Wrap checks and
// unchecks itself; Help's About is in the program's menu on macOS. Each
// runs once, chosen or by its shortcut.
//
//	go run ./examples/12-menus
package main

import (
	"github.com/lantervale/ember"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
)

func main() {
	n := newNotes()
	bar := kit.MenuBarOf(n.menus)
	win := platform.NewWindow(
		platform.Title("ember · menus"),
		platform.Size(640, 400),
		platform.FixedSize(),
		platform.Menus(n.menus),
	)
	win.Add(n.document(bar))

	ember.New().
		AddEntities(win).
		AddSystems(bar).
		MustRun()
}
