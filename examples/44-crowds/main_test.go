package main

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func run(t *testing.T) (*scene, *world.World) {
	t.Helper()
	win := platform.NewWindow(platform.Size(640, 384))
	s, err := newScene(win)
	require.NoError(t, err)
	return s, ember.New().AddEntities(win).AddSystems(s.systems()...)
}

func step(w *world.World, n int) {
	for range n {
		w.Tick(1.0 / 60)
	}
}

func TestTheCrowdFollowsTheBoxRoundTheRoomWithoutOverlapOrWalls(t *testing.T) {
	s, w := run(t)
	step(w, 900)

	near, touching, deep := 0, 0, 0
	for i, e := range s.crowd {
		b := s.space.BodyOf(e).Bounds()
		assert.Empty(t, s.space.Solids(geom.Rect{X: b.X + 0.01, Y: b.Y + 0.01, W: b.W - 0.02, H: b.H - 0.02}),
			"no body stands in a wall: %v", b)
		if e.Position().Dist(s.box.Position()) < 200 {
			near++
		}
		for _, o := range s.crowd[i+1:] {
			c := s.space.BodyOf(o).Bounds()
			ow, oh := min(b.X+b.W, c.X+c.W)-max(b.X, c.X), min(b.Y+b.H, c.Y+c.H)-max(b.Y, c.Y)
			if ow > 0 && oh > 0 {
				touching++
				if ow*oh > b.W*b.H/3 {
					deep++
				}
			}
		}
	}
	assert.Greater(t, near, bodies/2, "most of the crowd has kept up with the box")
	assert.LessOrEqual(t, float32(deep)/float32(touching), float32(0.05),
		"%d of %d touching pairs overlap by more than a third of a body", deep, touching)
}

func TestPStepsThePushOfEveryBody(t *testing.T) {
	s, w := run(t)
	press := func() {
		s.keys.SetKey(input.KeyP, true)
		step(w, 1)
		s.keys.SetKey(input.KeyP, false)
		step(w, 1)
	}
	for _, want := range []float32{0.5, 0.1, 1} {
		press()
		for _, e := range s.crowd {
			require.InDelta(t, want, s.space.BodyOf(e).Soft(), 1e-6)
		}
	}
	assert.Equal(t, "push 1 · P changes it · hold the mouse to lead the box", s.label.Text())
}

func TestHoldingTheMouseLeadsTheBox(t *testing.T) {
	s, w := run(t)
	s.keys.SetMouse(geom.V2(320, 192))
	s.keys.SetMouseButton(input.MouseLeft, true)
	step(w, 2)
	assert.Equal(t, geom.V2(320, 192), s.box.Position())
	s.keys.SetMouseButton(input.MouseLeft, false)
	step(w, 2)
	assert.NotEqual(t, geom.V2(320, 192), s.box.Position(), "let go, it takes up its loop again")
}

func TestTheBoxGoesRoundItsLoop(t *testing.T) {
	assert.Equal(t, loop[0], onLoop(0))
	assert.Equal(t, loop[1], onLoop(480))
	assert.Equal(t, geom.V2(560, 192), onLoop(608))
	assert.Equal(t, loop[0], onLoop(2*(480+256)))
}
