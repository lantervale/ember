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
	assert.False(t, inputfeed.Of(in).OnlyPointed(), "nothing moved")

	in.SetMouse(geom.V2(10, 10))
	begin(in)

	assert.True(t, inputfeed.Of(in).Changed())
	assert.True(t, inputfeed.Of(in).OnlyPointed())

	in.SetMouse(geom.V2(20, 10))
	in.SetKey(input.KeyA, true)
	begin(in)

	assert.True(t, inputfeed.Of(in).Changed())
	assert.False(t, inputfeed.Of(in).OnlyPointed(), "a key came with the move")

	in.SetMouseButton(input.MouseLeft, true)
	begin(in)

	assert.False(t, inputfeed.Of(in).OnlyPointed(), "a press, the pointer still")
}

func TestATurnOfTheWheelAloneIsToldApartFromOtherInput(t *testing.T) {
	in := &input.State{}
	in.AddWheel(geom.V2(0, 1))
	begin(in)

	assert.True(t, inputfeed.Of(in).Changed())
	assert.True(t, inputfeed.Of(in).OnlyPointed())

	in.AddWheel(geom.V2(0, 1))
	in.SetKey(input.KeyA, true)
	begin(in)

	assert.False(t, inputfeed.Of(in).OnlyPointed(), "a key came with the turn")
}
