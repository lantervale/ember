package input_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/stretchr/testify/assert"
)

func TestThePointerIsInTheWindowUntilItLeaves(t *testing.T) {
	in := &input.State{}
	begin(in)
	assert.True(t, in.PointerInside(), "nothing said otherwise")

	last := geom.V2(199, 40)
	in.SetMouse(last)
	in.SetPointerInside(false)
	assert.True(t, in.PointerInside(), "this frame began with it")
	begin(in)

	assert.False(t, in.PointerInside())
	assert.Equal(t, last, in.Mouse(), "its last place stays")
	assert.True(t, inputfeed.Of(in).PointerGone())

	back := geom.V2(10, 60)
	in.SetMouse(back)
	begin(in)

	assert.True(t, in.PointerInside(), "a move brings it back")
	assert.Equal(t, back, in.Mouse())
	assert.False(t, inputfeed.Of(in).PointerGone())
}

func TestLeavingTheWindowIsAMoveOfThePointer(t *testing.T) {
	in := &input.State{}
	in.SetMouse(geom.V2(10, 10))
	begin(in)

	in.SetPointerInside(false)
	begin(in)
	assert.True(t, inputfeed.Of(in).OnlyPointerMoved(), "what it was over changes, though its place does not")

	begin(in)
	assert.False(t, inputfeed.Of(in).Changed(), "it is away, and nothing moves")
}

func TestAPointerThatDragsIsNotGoneUntilItLetsGo(t *testing.T) {
	in := &input.State{}
	in.SetMouse(geom.V2(10, 10))
	in.SetMouseButton(input.MouseLeft, true)
	begin(in)

	in.SetMouse(geom.V2(-50, 10))
	in.SetPointerInside(false)
	begin(in)
	assert.False(t, in.PointerInside())
	assert.Equal(t, geom.V2(-50, 10), in.Mouse(), "a drag follows it")
	assert.False(t, inputfeed.Of(in).PointerGone())

	in.SetMouseButton(input.MouseLeft, false)
	begin(in)
	assert.False(t, inputfeed.Of(in).PointerGone(), "the release is the drag's")

	begin(in)
	assert.True(t, inputfeed.Of(in).PointerGone())
	assert.True(t, inputfeed.Of(in).OnlyPointerMoved())
}

func TestTheWheelTurnsWhatIsUnderAPointerAway(t *testing.T) {
	in := &input.State{}
	in.SetPointerInside(false)
	in.AddWheel(geom.V2(0, 1))
	begin(in)
	assert.False(t, inputfeed.Of(in).PointerGone())

	begin(in)
	assert.True(t, inputfeed.Of(in).PointerGone())
}
