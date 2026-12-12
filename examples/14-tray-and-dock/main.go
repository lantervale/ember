// The tray and the Dock: a forge strikes swords from its tray icon's menu,
// near the clock, or from its Dock icon's menu, on a right click. The Dock
// icon's badge counts the swords, and the forge asks for attention three
// seconds after a click on Call me, time to switch to another program.
// One menu model makes both menus.
//
//	go run ./examples/14-tray-and-dock
package main

import (
	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

func main() {
	win := platform.NewWindow(
		platform.Title("ember · tray and dock"),
		platform.Size(640, 360),
		platform.FixedSize(),
	)
	forge := newForge()
	win.Add(forge.page)

	ember.New().
		AddEntities(win, forge.tray, forge.icon).
		On(world.Update, "forge", forge.Update).
		MustRun()
}
