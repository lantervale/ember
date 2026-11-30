// Crowds: 300 soft bodies chase a red box round a walled room. Each walks
// straight at it through the collision space; being soft, they never jam
// on each other but slide round, press round the box and along the walls
// and pillars, and stand apart. The box circles the room on its own; hold
// the left mouse button to lead it. P changes how fast they push apart.
//
//	go run ./examples/44-crowds
package main

import (
	"embed"
	"log"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
)

//go:embed tiles.png
var files embed.FS

func main() {
	win := platform.NewWindow(
		platform.Title("ember · crowds"),
		platform.Size(640, 384),
		platform.FixedSize(),
	)
	s, err := newScene(win)
	if err != nil {
		log.Fatal(err)
	}

	ember.New().
		AddEntities(win).
		AddSystems(s.systems()...).
		MustRun()
}
