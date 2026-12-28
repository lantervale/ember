package ios

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
)

const (
	thumb = uintptr(0x1000)
	index = uintptr(0x2000)
)

func TestATapIsAClickWhereTheFingerIs(t *testing.T) {
	in := &input.State{}
	f := newFingers(in)
	at := geom.V2(40, 60)

	f.down(thumb, at)
	frame(in, f)
	assert.Equal(t, at, in.Mouse())
	assert.True(t, in.Pressed(input.MouseLeft))
	require.Len(t, in.Touches(), 1)
	assert.Equal(t, input.Touch{ID: 1, Source: input.Touchscreen, At: at, Phase: input.TouchBegan}, in.Touches()[0])

	f.up(thumb, at)
	inputfeed.Of(in).BeginFrame()
	assert.True(t, in.Released(input.MouseLeft))
	assert.True(t, in.PointerInside(), "released over what is under the finger")
	assert.Equal(t, input.TouchLifted, in.Touches()[0].Phase)

	f.frameSeen()
	frame(in, f)
	assert.False(t, in.PointerInside(), "no finger hovers")
	assert.Empty(t, in.Touches())
}

func TestATapBetweenTwoFramesIsStillAClick(t *testing.T) {
	in := &input.State{}
	f := newFingers(in)

	f.down(thumb, geom.V2(5, 5))
	f.up(thumb, geom.V2(5, 5))

	frame(in, f)
	assert.True(t, in.Pressed(input.MouseLeft))
	assert.True(t, in.PointerInside())

	inputfeed.Of(in).BeginFrame()
	assert.True(t, in.Released(input.MouseLeft))
	assert.True(t, in.PointerInside(), "released over what is under the finger")
}

func TestThePointerFollowsTheFirstFingerDown(t *testing.T) {
	in := &input.State{}
	f := newFingers(in)

	f.down(thumb, geom.V2(10, 10))
	f.down(index, geom.V2(200, 200))
	f.move(index, geom.V2(220, 200))
	f.move(thumb, geom.V2(12, 10))
	frame(in, f)
	assert.Equal(t, geom.V2(12, 10), in.Mouse())
	assert.Len(t, in.Touches(), 2)

	f.up(thumb, geom.V2(12, 10))
	f.move(index, geom.V2(240, 200))
	frame(in, f)
	assert.False(t, in.Down(input.MouseLeft))
	assert.Equal(t, geom.V2(12, 10), in.Mouse(), "the finger left does not take the pointer")

	f.up(index, geom.V2(240, 200))
	inputfeed.Of(in).BeginFrame()
	assert.False(t, in.Released(input.MouseLeft), "nor does it click as it lifts")
}

func TestACancelledTouchClicksNothing(t *testing.T) {
	in := &input.State{}
	f := newFingers(in)
	f.down(thumb, geom.V2(10, 10))
	frame(in, f)

	f.cancel(thumb)
	inputfeed.Of(in).BeginFrame()

	assert.False(t, in.Down(input.MouseLeft))
	assert.False(t, in.PointerInside())
	assert.True(t, inputfeed.Of(in).PressCancelled())
	assert.Equal(t, input.TouchLifted, in.Touches()[0].Phase)
}

func TestAnUnknownFingerIsNoTouch(t *testing.T) {
	in := &input.State{}
	f := newFingers(in)

	f.move(thumb, geom.V2(1, 1))
	f.up(thumb, geom.V2(1, 1))
	f.cancel(thumb)
	frame(in, f)

	assert.Empty(t, in.Touches())
	assert.False(t, in.Pressed(input.MouseLeft))
}

// frame is one of the World's, as the runner has it.
func frame(in *input.State, f *fingers) {
	inputfeed.Of(in).BeginFrame()
	f.frameSeen()
}
