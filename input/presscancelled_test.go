package input_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
)

func TestACancelledPressIsToldForTheFrameThatLetsGo(t *testing.T) {
	in := &input.State{}
	feed := inputfeed.Of(in)
	in.SetMouse(geom.V2(10, 10))
	in.SetMouseButton(input.MouseLeft, true)
	begin(in)
	assert.False(t, feed.PressCancelled())

	feed.CancelPress()
	begin(in)
	assert.True(t, feed.PressCancelled())
	assert.True(t, in.Released(input.MouseLeft))
	assert.False(t, in.PointerInside())

	begin(in)
	assert.False(t, feed.PressCancelled())
}

func TestAPressCancelledBeforeAFrameSawItIsSeenDownThenCancelled(t *testing.T) {
	in := &input.State{}
	feed := inputfeed.Of(in)
	in.SetMouseButton(input.MouseLeft, true)
	feed.CancelPress()

	begin(in)
	assert.True(t, in.Pressed(input.MouseLeft))
	assert.False(t, feed.PressCancelled())

	begin(in)
	assert.True(t, feed.PressCancelled())
}

func TestCancellingNoPressCancelsNotTheNext(t *testing.T) {
	in := &input.State{}
	feed := inputfeed.Of(in)
	feed.CancelPress()
	begin(in)
	assert.False(t, feed.PressCancelled())

	in.SetMouseButton(input.MouseLeft, true)
	begin(in)
	in.SetMouseButton(input.MouseLeft, false)
	begin(in)
	assert.False(t, feed.PressCancelled())
}

func TestAPressAfterACancelledOneIsItsOwn(t *testing.T) {
	in := &input.State{}
	feed := inputfeed.Of(in)
	in.SetMouseButton(input.MouseLeft, true)
	begin(in)

	feed.CancelPress()
	in.SetMouse(geom.V2(4, 4))
	in.SetMouseButton(input.MouseLeft, true)
	begin(in)
	assert.True(t, feed.PressCancelled())

	begin(in)
	assert.True(t, in.Pressed(input.MouseLeft))
	assert.False(t, feed.PressCancelled())

	in.SetMouseButton(input.MouseLeft, false)
	begin(in)
	assert.False(t, feed.PressCancelled())
}
