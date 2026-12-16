//go:build darwin

package desktop //nolint:testpackage // presses a chord as the Edit menu does

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/platform/menu"
)

// An Edit item presses its chord as typed: Command held while C goes
// down this frame, both up the next.
func TestAnEditItemPressesItsChordAsTyped(t *testing.T) {
	var in input.State
	feed := inputfeed.Of(&in)

	press(&in, menu.Chord{Key: input.KeyC, Mods: menu.Primary})
	feed.BeginFrame()
	assert.True(t, in.Down(input.KeySuper), "Command held")
	assert.True(t, in.Pressed(input.KeyC), "C pressed")

	feed.BeginFrame()
	assert.False(t, in.Down(input.KeyC), "C let go")
	assert.False(t, in.Down(input.KeySuper), "Command let go")
}

// editChords are the standard Edit items' chords: copy, cut, paste, undo
// and redo.
func editChords() map[string]menu.Chord {
	return map[string]menu.Chord{
		"copy":  {Key: input.KeyC, Mods: menu.Primary},
		"cut":   {Key: input.KeyX, Mods: menu.Primary},
		"paste": {Key: input.KeyV, Mods: menu.Primary},
		"undo":  {Key: input.KeyZ, Mods: menu.Primary},
		"redo":  {Key: input.KeyZ, Mods: menu.Primary | menu.Shift},
	}
}

// heldModifiers holds the chord's modifiers down in in, as the hand does
// for a key equivalent, and begins a frame.
func heldModifiers(in *input.State, chord menu.Chord) {
	for _, m := range modifierKeys {
		if chord.Mods&m.mod != 0 {
			in.SetKey(m.key, true)
		}
	}
	inputfeed.Of(in).BeginFrame()
}

// modifiersDown reports whether every modifier of chord is down in in.
func modifiersDown(in *input.State, chord menu.Chord) bool {
	for _, m := range modifierKeys {
		if chord.Mods&m.mod != 0 && !in.Down(m.key) {
			return false
		}
	}
	return true
}

func TestAnEditItemPressesItsChordWhileTheHandHoldsTheModifiers(t *testing.T) {
	for name, chord := range editChords() {
		t.Run(name, func(t *testing.T) {
			var in input.State
			feed := inputfeed.Of(&in)
			heldModifiers(&in, chord)

			press(&in, chord)
			feed.BeginFrame()

			assert.True(t, modifiersDown(&in, chord), "the modifiers stay held by the hand that pressed the key equivalent")
			assert.True(t, in.Pressed(chord.Key), "the key pressed")

			feed.BeginFrame()

			assert.False(t, in.Down(chord.Key), "the key let go")
			assert.True(t, modifiersDown(&in, chord), "the modifiers stay down until the hand lets them go")
		})
	}
}

func TestAnEditItemClickedPressesAndReleasesItsWholeChord(t *testing.T) {
	for name, chord := range editChords() {
		t.Run(name, func(t *testing.T) {
			var in input.State
			feed := inputfeed.Of(&in)

			press(&in, chord)
			feed.BeginFrame()

			assert.True(t, modifiersDown(&in, chord), "the modifiers pressed with the key")
			assert.True(t, in.Pressed(chord.Key), "the key pressed")

			feed.BeginFrame()

			assert.False(t, in.Down(chord.Key), "the key let go")
			assert.False(t, in.Down(input.KeySuper) || in.Down(input.KeyShift), "the modifiers let go: nobody holds them")
		})
	}
}

func TestAnEditItemKeepsTheHeldModifiersWhileAFieldHoldsTheKeyboard(t *testing.T) {
	for name, chord := range editChords() {
		t.Run(name, func(t *testing.T) {
			var in input.State
			feed := inputfeed.Of(&in)
			heldModifiers(&in, chord)
			feed.CaptureKeyboard()

			press(&in, chord)
			feed.BeginFrame()

			for _, m := range modifierKeys {
				if chord.Mods&m.mod != 0 {
					held := feed.RawDown(int(m.key))
					assert.True(t, held, "%s stays held: a field holding the keyboard hides it from Down only", m.key)
				}
			}
			assert.True(t, feed.RawPressed(int(chord.Key)), "the key pressed")
		})
	}
}
