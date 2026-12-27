package ios

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
)

func TestTheScreensKeyboardTypes(t *testing.T) {
	in := &input.State{}
	keyboard := newTyping(in)

	keyboard.insert("né\n")
	inputfeed.Of(in).BeginFrame()

	assert.Equal(t, []rune("né"), in.Text())
	assert.True(t, in.Pressed(input.KeyEnter))

	inputfeed.Of(in).BeginFrame()
	assert.True(t, in.Released(input.KeyEnter))
}

func TestErasingIsTheBackspaceKey(t *testing.T) {
	in := &input.State{}
	keyboard := newTyping(in)

	keyboard.erase()
	inputfeed.Of(in).BeginFrame()

	assert.True(t, in.Pressed(input.KeyBackspace))
}

func TestAPluggedInKeyHeldErasesOnceThenRepeats(t *testing.T) {
	const backspace = 0x2a
	in := &input.State{}
	keyboard := newTyping(in)

	keyboard.key(backspace, true)
	keyboard.erase()
	inputfeed.Of(in).BeginFrame()
	assert.True(t, in.Pressed(input.KeyBackspace))
	assert.False(t, inputfeed.Of(in).RawRepeated(int(input.KeyBackspace)), "the press itself")

	keyboard.erase()
	inputfeed.Of(in).BeginFrame()
	assert.True(t, in.Down(input.KeyBackspace), "still held")
	assert.True(t, inputfeed.Of(in).RawRepeated(int(input.KeyBackspace)))

	keyboard.key(backspace, false)
	inputfeed.Of(in).BeginFrame()
	assert.True(t, in.Released(input.KeyBackspace))
}

func TestAKeyIsItsPlaceOnTheKeyboard(t *testing.T) {
	for usage, want := range map[int]input.Key{
		0x04: input.KeyA,
		0x1d: input.KeyZ,
		0x1e: input.Key1,
		0x26: input.Key9,
		0x27: input.Key0,
		0x45: input.KeyF12,
		0x68: input.KeyF13,
		0x61: input.KeyPad9,
		0x4f: input.KeyRight,
		0xe1: input.KeyLeftShift,
		0xe7: input.KeyRightSuper,
	} {
		got, known := keyOf(usage)
		assert.True(t, known, "%#x", usage)
		assert.Equal(t, want, got, "%#x", usage)
	}

	_, known := keyOf(0x32)
	assert.False(t, known)
}
