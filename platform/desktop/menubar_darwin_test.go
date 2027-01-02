//go:build darwin

package desktop //nolint:testpackage // presses a chord as the Edit menu does

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/platform"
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

func TestAnItemThatLeavesItsKeyToTheWindowRunsByAClickAlone(t *testing.T) {
	for name, c := range map[string]struct {
		options []menu.Option
		byKey   bool
		runs    int
		pressed bool
	}{
		"by its key":                         {options: []menu.Option{menu.KeyToWindow()}, byKey: true, pressed: true},
		"by a click":                         {options: []menu.Option{menu.KeyToWindow()}, runs: 1},
		"by the key of one that keeps it":    {byKey: true, runs: 1},
		"by a click of one that has its key": {runs: 1},
	} {
		t.Run(name, func(t *testing.T) {
			runs := 0
			options := []menu.Option{
				menu.Shortcut(input.KeyF, menu.Primary),
				menu.Action(func() { runs++ }),
			}
			options = append(options, c.options...)
			find := menu.NewItem("Find", options...)
			chord, _ := find.Shortcut()
			shown := macMenus{tags: []chosen{{item: find, chord: chord}}}
			front := platform.NewWindow()

			shown.choose(0, c.byKey, front)
			inputfeed.Of(front.Input()).BeginFrame()

			assert.Equal(t, c.runs, runs)
			assert.Equal(t, c.pressed, front.Input().Pressed(input.KeyF))
		})
	}
}

func TestAnItemIsChosenByItsKeyWhereThatKeyIsPressed(t *testing.T) {
	const f1 = "\uf704"
	for name, c := range map[string]struct {
		pressed string
		held    uint
		key     string
		mods    uint
		is      bool
	}{
		"its shortcut":                           {"f", commandMask, "f", commandMask, true},
		"its digit on a keyboard that shifts it": {"0", commandMask | shiftMask, "0", commandMask, true},
		"Return in the open menu":                {"\r", 0, "f", commandMask, false},
		"a letter typed before":                  {"f", 0, "f", commandMask, false},
		"a key of no modifier":                   {f1, 0, f1, 0, true},
		"Return on an item of no modifier":       {"\r", 0, f1, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.is, feignIsKeyOf(c.pressed, c.held, c.key, c.mods))
		})
	}
}
