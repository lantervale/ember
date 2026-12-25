package main

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/mesh"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/scene"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/world"
)

const (
	// turn is how far the eye turns for a point of the mouse, in radians.
	turn = 0.004
	// upright is how far the eye looks up or down at most, short of
	// straight up, where the turn would flip.
	upright = 1.5
)

// Cube is one of the coloured cubes standing round the eye.
type Cube struct {
	*world.BasicEntity
	scene.Transform
	render.Model
}

// Eye is the camera in the middle, which the mouse turns.
type Eye struct {
	*world.BasicEntity
	scene.Transform
	render.Camera
}

// ring is twelve cubes in a circle round the origin, each a colour of its
// own, so the eye can tell how far it has turned.
func ring() []world.Identifier {
	var cubes []world.Identifier
	for i := range 12 {
		angle := float32(i) / 12 * 2 * geom.Pi
		at := geom.FromAngle(angle).Scale(6)
		colour := color.HSV(float32(i)*30, 0.6, 0.9)
		cube := &Cube{
			BasicEntity: world.NewBasic(),
			Transform:   scene.At(at.X, 0, at.Y),
			Model: render.Model{
				Mesh:     mesh.Cube(1),
				Material: &render.Material{Albedo: colour, Unlit: true},
			},
		}
		cubes = append(cubes, cube)
	}
	return cubes
}

// hints is what the line at the top says, by whether the eye holds the
// pointer.
const (
	freeHint   = "Click to look around."
	lockedHint = "Move the mouse to turn. Escape gives it back."
	lostHint   = "The system took the mouse back. Click to look again."
)

// look turns the eye with the locked mouse: a click locks the pointer,
// Escape gives it back, and while it is held every point it moves turns
// the eye, with no edge to stop it.
type look struct {
	window *platform.Window
	eye    *Eye
	hint   *ui.Node
	lost   world.Reader[platform.PointerUnlocked]

	yaw, pitch float32
}

func newLook(win *platform.Window, eye *Eye) *look {
	l := &look{window: win, eye: eye}
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
	)
	l.hint = kit.Label(
		freeHint,
		ui.ID("hint"),
	)
	doc.Body().Append(l.hint)
	win.Add(doc)
	return l
}

func (l *look) Update(f world.Frame) {
	in := l.window.Input()
	for range l.lost.Read(f.World) {
		l.hint.SetText(lostHint)
	}

	switch {
	case !l.window.PointerLocked() && in.Pressed(input.MouseLeft):
		l.window.LockPointer()
		l.hint.SetText(lockedHint)
	case l.window.PointerLocked() && in.Pressed(input.KeyEscape):
		l.window.UnlockPointer()
		l.hint.SetText(freeHint)
	case l.window.PointerLocked():
		l.turn(in.MouseDelta())
	}
}

// turn turns the eye by moved, in points: sideways about the vertical,
// up and down short of upright.
func (l *look) turn(moved geom.Vec2) {
	l.yaw -= moved.X * turn
	l.pitch -= moved.Y * turn
	l.pitch = geom.Clamp(l.pitch, -upright, upright)

	sideways := geom.QuatEuler(0, l.yaw, 0)
	upDown := geom.QuatEuler(l.pitch, 0, 0)
	l.eye.Rotation = sideways.Mul(upDown)
}
