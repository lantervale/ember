package main

import (
	"fmt"
	"math/rand/v2"

	"github.com/lantervale/ember/collide"
	"github.com/lantervale/ember/collide/tiles"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/world"
)

const (
	// bodies is how many soft bodies chase the box, each walking speed
	// points a second.
	bodies = 300
	speed  = 60
	// pace is how many points a second the box goes round its loop.
	pace = 40
)

// loop is the box's way round the room when no one leads it: the aisle
// between the walls and the pillars, corner to corner.
var loop = [...]geom.Vec2{ //nolint:gochecknoglobals // the example's path
	{X: 80, Y: 64}, {X: 560, Y: 64}, {X: 560, Y: 320}, {X: 80, Y: 320},
}

// pushes are the values P steps through: how fast overlapping bodies are
// pushed apart, from 0 to 1.
var pushes = [...]float32{1, 0.5, 0.1} //nolint:gochecknoglobals // the example's table of pushes

// scene is the room, the box the crowd chases, the crowd and the space
// they move through.
type scene struct {
	walls *twod.TileMap
	box   *twod.Polygon
	crowd []*twod.Polygon
	space *collide.Space
	keys  *input.State
	label *twod.Text
	// along is how far round its loop the box has gone.
	along float32
	push  int
}

// newScene builds the room in win, the box, and the crowd spread over the
// floor.
func newScene(win *platform.Window) (*scene, error) {
	sheet, err := twod.LoadTexture(files, "tiles.png", twod.Pixelated())
	if err != nil {
		return nil, err
	}
	s := &scene{
		walls: twod.NewTileMap(twod.NewTileset(sheet, twod.Cell(16, 16), tiles.Solid(wall)),
			twod.ASCII(room, legend()),
			twod.CellSize(32, 32),
		),
		space: collide.NewSpace(),
		keys:  win.Input(),
	}
	s.space.AddSolid(tiles.Of(s.walls))
	win.Add(s.walls)

	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // a fixed scatter, not a secret
	for len(s.crowd) < bodies {
		x, y := r.IntN(s.walls.Columns()), r.IntN(s.walls.Rows())
		if s.walls.At(x, y) != floor {
			continue
		}
		at := s.walls.Center(x, y).Add(geom.V2(r.Float32()*16-8, r.Float32()*22-11))
		e := box(at, color.Hex("#6fa64c"))
		e.Add(collide.NewBody(collide.Box(16, 10), collide.Soft(pushes[0])))
		s.crowd = append(s.crowd, e)
		win.Add(e)
	}

	s.box = box(loop[0], color.Hex("#d9534f"))
	s.box.Add(collide.NewBody(collide.Box(16, 10)))
	s.label = twod.NewText("", twod.Color(color.White), twod.Pivot(0, 0), twod.At(8, 8))
	s.showPush()
	win.Add(s.box, s.label)
	return s, nil
}

// box is a 16×10 box filled with c and outlined, centred on at: a body's
// own shape, so what is drawn is what collides, and where two overlap
// shows.
func box(at geom.Vec2, c color.Color) *twod.Polygon {
	corners := []geom.Vec2{{X: -8, Y: -5}, {X: 8, Y: -5}, {X: 8, Y: 5}, {X: -8, Y: 5}}
	return twod.NewPolygon(corners, twod.Color(c), twod.At(at.X, at.Y)).
		Add(twod.NewLine(corners, twod.Closed(), twod.Width(1), twod.Color(color.Hex("#1e2a1a"))))
}

func (s *scene) systems() []world.System {
	return []world.System{collide.NewTracker(s.space), &lead{s}, &chase{s}, &pushKey{s}}
}

func (s *scene) showPush() {
	s.label.SetText(fmt.Sprintf("push %g · P changes it · hold the mouse to lead the box", pushes[s.push]))
}

// lead moves the box each fixed step: round its loop, or to the pointer
// while the left button is held. The box is put there, not moved through
// the space, so the crowd never stops it.
type lead struct{ *scene }

func (l *lead) Phase() world.Phase { return world.FixedUpdate }

func (l *lead) Update(f world.Frame) {
	if l.keys.Down(input.MouseLeft) {
		l.box.SetPosition(l.keys.Mouse())
		return
	}
	l.along += pace * f.DT
	l.box.SetPosition(onLoop(l.along))
}

// onLoop is the point along points round the loop.
func onLoop(along float32) geom.Vec2 {
	var length float32
	for i, a := range loop {
		length += a.Dist(loop[(i+1)%len(loop)])
	}
	along -= length * float32(int(along/length))
	for i, a := range loop {
		b := loop[(i+1)%len(loop)]
		if d := a.Dist(b); along <= d {
			return a.Add(b.Sub(a).Scale(along / d))
		}
		along -= a.Dist(b)
	}
	return loop[0]
}

// chase walks every body of the crowd straight at the box through the
// space, which stops it at walls and at the box and lets it slide round
// the other bodies.
type chase struct{ *scene }

func (c *chase) Phase() world.Phase { return world.FixedUpdate }

func (c *chase) Update(f world.Frame) {
	to := c.box.Position()
	for _, e := range c.crowd {
		if d := to.Sub(e.Position()); d.LenSq() > 1 {
			c.space.Move(e, d.Normalize().Scale(speed*f.DT))
		}
	}
}

// pushKey steps every body's push through pushes when P is pressed.
type pushKey struct{ *scene }

func (p *pushKey) Update(world.Frame) {
	if !p.keys.Pressed(input.KeyP) {
		return
	}
	p.push = (p.push + 1) % len(pushes)
	for _, e := range p.crowd {
		p.space.BodyOf(e).SetSoft(pushes[p.push])
	}
	p.showPush()
}
