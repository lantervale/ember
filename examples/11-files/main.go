// Files: a note opened and saved through the system's Open and Save
// dialogs, which show as sheets on the window while the program keeps
// running. Bundled as an app, it also opens the text files the system
// hands it: a double click in the Finder, a file dropped on its Dock
// icon, the files it is started with.
//
//	go run ./examples/11-files
package main

import (
	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
)

func main() {
	win := platform.NewWindow(
		platform.Title("ember · files"),
		platform.Size(640, 440),
		platform.FixedSize(),
	)
	n := newNotes(win)

	ember.New().
		AddEntities(win).
		AddSystems(&files{notes: n}).
		MustRun()
}
