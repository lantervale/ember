package main

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/scene"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sceneUnderTest is the example as main builds it, headless: without a backend the
// window locks the pointer as a test asks.
type sceneUnderTest struct {
	world  *world.World
	window *platform.Window
	look   *look
	eye    *Eye
}

func newScene(t *testing.T) *sceneUnderTest {
	t.Helper()
	win := platform.NewWindow(platform.Size(800, 600))
	eye := &Eye{
		BasicEntity: world.NewBasic(),
		Transform:   scene.At(0, 0, 0),
		Camera:      render.Camera{},
	}
	l := newLook(win, eye)
	w := ember.New().
		AddEntities(win, eye).
		AddEntities(ring()...).
		AddSystems(l)
	w.RunFrames(2)
	return &sceneUnderTest{world: w, window: win, look: l, eye: eye}
}

func (s *sceneUnderTest) press(b input.Button) {
	in := s.window.Input()
	switch b := b.(type) {
	case input.Key:
		in.SetKey(b, true)
		s.world.RunFrames(1)
		in.SetKey(b, false)
	case input.MouseButton:
		in.SetMouseButton(b, true)
		s.world.RunFrames(1)
		in.SetMouseButton(b, false)
	}
	s.world.RunFrames(1)
}

func (s *sceneUnderTest) moveTo(at geom.Vec2) {
	s.window.Input().SetMouse(at)
	s.world.RunFrames(1)
}

func TestAClickLocksThePointerAndTheMouseTurnsTheEyePastTheEdge(t *testing.T) {
	s := newScene(t)
	s.moveTo(geom.V2(400, 300))

	s.press(input.MouseLeft)

	require.True(t, s.window.PointerLocked())
	assert.Equal(t, lockedHint, s.look.hint.Text())

	s.moveTo(geom.V2(-2000, 300))
	after := s.look.yaw
	s.moveTo(geom.V2(-6000, 300))

	assert.Greater(t, after, float32(0), "moved left, the eye turns left")
	assert.InDelta(t, after+4000*turn, s.look.yaw, 1e-3, "it keeps turning thousands of points past the screen's edge")
	assert.NotEqual(t, geom.Quat{}, s.eye.Rotation)
}

func TestTheEyeLooksUpAndDownShortOfUpright(t *testing.T) {
	s := newScene(t)
	s.moveTo(geom.V2(400, 300))
	s.press(input.MouseLeft)

	s.moveTo(geom.V2(400, -100000))

	assert.InDelta(t, upright, s.look.pitch, 1e-6)
}

func TestEscapeGivesThePointerBackAndTheEyeKeepsItsTurn(t *testing.T) {
	s := newScene(t)
	s.moveTo(geom.V2(400, 300))
	s.press(input.MouseLeft)
	s.moveTo(geom.V2(0, 300))
	turned := s.look.yaw

	s.press(input.KeyEscape)

	assert.False(t, s.window.PointerLocked())
	assert.Equal(t, freeHint, s.look.hint.Text())

	s.moveTo(geom.V2(800, 300))

	assert.InDelta(t, turned, s.look.yaw, 1e-6, "a free mouse turns nothing")
}

func TestLosingTheFocusGivesThePointerBack(t *testing.T) {
	s := newScene(t)
	s.moveTo(geom.V2(400, 300))
	s.press(input.MouseLeft)

	s.window.SetFocused(false)
	s.world.RunFrames(2)

	assert.False(t, s.window.PointerLocked())
	assert.Equal(t, lostHint, s.look.hint.Text())
}
