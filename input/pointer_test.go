package input_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/stretchr/testify/assert"
)

func begin(in *input.State) { inputfeed.Of(in).BeginFrame() }

func TestALockedPointerMovesWithNoEdge(t *testing.T) {
	in := &input.State{}
	in.SetMouse(geom.V2(100, 100))
	begin(in)

	inputfeed.Of(in).SetPointerLocked(true)
	begin(in)

	assert.True(t, in.PointerLocked())
	assert.Equal(t, geom.Vec2{}, in.MouseDelta())

	in.SetMouse(geom.V2(-4000, 100))
	begin(in)

	assert.Equal(t, geom.V2(-4100, 0), in.MouseDelta(), "past the window's and the screen's edge")
}

func TestLockingOrUnlockingTheFrameAfterReadsNoMovement(t *testing.T) {
	in := &input.State{}
	in.SetMouse(geom.V2(100, 100))
	begin(in)
	inputfeed.Of(in).SetPointerLocked(true)
	in.SetMouse(geom.V2(-4000, 100))
	begin(in)
	in.SetMouse(geom.V2(-4200, 100))
	begin(in)

	inputfeed.Of(in).SetPointerLocked(false)
	in.SetMouse(geom.V2(100, 100))
	begin(in)

	assert.False(t, in.PointerLocked())
	assert.Equal(t, geom.Vec2{}, in.MouseDelta(), "the pointer given back where it left is no move")
	assert.Equal(t, geom.V2(100, 100), in.Mouse())

	in.SetMouse(geom.V2(110, 100))
	begin(in)

	assert.Equal(t, geom.V2(10, 0), in.MouseDelta())
}
