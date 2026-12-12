// Pointer lock: an eye in a ring of cubes, turned by the mouse. A click
// locks the pointer: it hides, stays in the window, and its movement turns
// the eye past every edge of the window and the screen. Escape gives it
// back where it was, and so does switching to another program.
//
//	go run ./examples/53-pointer-lock
package main

import (
	"github.com/lantervale/ember"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/scene"
	"github.com/lantervale/ember/world"
)

func main() {
	win := platform.NewWindow(
		platform.Title("ember · pointer lock"),
		platform.Size(800, 600),
		platform.Background(color.Hex("#202028")),
	)
	eye := &Eye{
		BasicEntity: world.NewBasic(),
		Transform:   scene.At(0, 0, 0),
		Camera:      render.Camera{},
	}

	ember.New().
		AddEntities(win, eye).
		AddEntities(ring()...).
		AddSystems(newLook(win, eye)).
		MustRun()
}
