package input_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/stretchr/testify/assert"
)

func TestAPointerMoveAloneIsToldApartFromOtherInput(t *testing.T) {
	in := &input.State{}
	begin(in)

	assert.False(t, inputfeed.Of(in).Changed())
	assert.False(t, inputfeed.Of(in).OnlyPointerMoved(), "nothing moved")

	in.SetMouse(geom.V2(10, 10))
	begin(in)

	assert.True(t, inputfeed.Of(in).Changed())
	assert.True(t, inputfeed.Of(in).OnlyPointerMoved())

	in.SetMouse(geom.V2(20, 10))
	in.SetKey(input.KeyA, true)
	begin(in)

	assert.True(t, inputfeed.Of(in).Changed())
	assert.False(t, inputfeed.Of(in).OnlyPointerMoved(), "a key came with the move")

	in.SetMouseButton(input.MouseLeft, true)
	begin(in)

	assert.False(t, inputfeed.Of(in).OnlyPointerMoved(), "a press, the pointer still")
}
