package desktop //nolint:testpackage // reads the bar plan the darwin glue draws

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform/menu"
)

// titles are the titles of entries, a separator written "-".
func titles(entries []barEntry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.title
		if e.separator {
			out[i] = "-"
		}
	}
	return out
}

// The bar is the program's own menu first, its menus with Edit after File,
// and the Window menu last, as a Mac user expects.
func TestTheMacBarHasTheMenusAMacUserExpects(t *testing.T) {
	open := menu.NewItem("Open…",
		menu.Shortcut(input.KeyO, menu.Primary),
	)
	program := menu.New("",
		menu.Submenu("File",
			open,
		),
		menu.Submenu("View"),
	)

	bar := macBar("Light", program)

	assert.Equal(t, []string{"Light", "File", "Edit", "View", "Window"}, titles(bar))
	app := bar[0].submenu
	assert.Equal(t, []string{"About Light", "-", "Hide Light", "Hide Others", "Show All", "-", "Quit Light"}, titles(app))
	assert.Equal(t, "terminate:", app[6].selector)
	assert.Equal(t, "q", app[6].key)
	assert.Equal(t, commandMask, app[6].mods)
	assert.Equal(t, commandMask|optionMask, app[3].mods, "Hide Others is Option-Command-H")
	assert.True(t, bar[4].windows, "the Window menu lists the windows")

	file := bar[1].submenu
	require.Len(t, file, 1)
	assert.Same(t, open, file[0].chosen.item)
	assert.Equal(t, "o", file[0].key)
	assert.Equal(t, commandMask, file[0].mods)
}

// The bar shows menu.Bar: a program's Edit menu holds the standard items
// and its own; a program without menus gets the program's menu, Edit and
// Window.
func TestTheEditMenuIsTheModelsStandardOne(t *testing.T) {
	program := menu.New("",
		menu.Submenu("File"),
		menu.Submenu("Edit",
			menu.NewItem("Find"),
		),
	)

	withEdit := macBar("Light", program)
	without := macBar("Light", nil)

	assert.Equal(t, []string{"Light", "File", "Edit", "Window"}, titles(withEdit))
	want := []string{"Undo", "Redo", "-", "Cut", "Copy", "Paste", "Select All", "-", "Find"}
	assert.Equal(t, want, titles(withEdit[2].submenu))
	assert.Equal(t, []string{"Light", "Edit", "Window"}, titles(without))
}

// A standard Edit item presses its chord into the window in front, so
// ember's text fields do what they do for the keys; an item of the
// program's runs its own action.
func TestTheStandardEditItemsPressTheirChords(t *testing.T) {
	program := menu.New("",
		menu.Submenu("Edit",
			menu.NewItem("Find", menu.Shortcut(input.KeyF, menu.Primary)),
		),
	)

	edit := macBar("Light", program)[1].submenu

	copyItem := edit[4]
	assert.True(t, copyItem.chosen.press)
	assert.Equal(t, menu.Chord{Key: input.KeyC, Mods: menu.Primary}, copyItem.chosen.chord)
	assert.Equal(t, "c", copyItem.key)
	redo := edit[1]
	assert.Equal(t, menu.Chord{Key: input.KeyZ, Mods: menu.Primary | menu.Shift}, redo.chosen.chord)
	assert.Equal(t, commandMask|shiftMask, redo.mods)
	find := edit[8]
	assert.False(t, find.chosen.press, "Find is the program's")
}

// An item's state, a submenu and a separator come through as they are.
func TestAnItemsStateComesThrough(t *testing.T) {
	grid := menu.NewItem("Grid", menu.Checked())
	save := menu.NewItem("Save", menu.Disabled())
	program := menu.New("",
		menu.Submenu("View",
			grid,
			menu.Separator(),
			menu.Submenu("Zoom",
				menu.NewItem("In"),
			),
			save,
		),
	)

	view := macBar("Light", program)[2].submenu

	assert.Equal(t, []string{"Grid", "-", "Zoom", "Save"}, titles(view))
	assert.True(t, view[0].checked)
	assert.Equal(t, []string{"In"}, titles(view[2].submenu))
	assert.True(t, view[3].disabled)
}

// A key equivalent is the character AppKit matches: a letter in lower
// case, the modifiers apart; the arrows, the F keys and the editing keys
// as their function-key characters; false for a key AppKit can't match.
func TestAKeyEquivalentIsTheCharacterAppKitMatches(t *testing.T) {
	for key, want := range map[input.Key]string{ //nolint:exhaustive // the keys under test
		input.KeyA:         "a",
		input.Key1:         "1",
		input.KeyComma:     ",",
		input.KeyEnter:     "\r",
		input.KeyEscape:    "\x1b",
		input.KeyBackspace: "\b",
		input.KeyUp:        "",
		input.KeyF1:        "",
		input.KeyF12:       "",
		input.KeyDelete:    "",
	} {
		got, ok := keyEquivalent(key)
		assert.True(t, ok, key.String())
		assert.Equal(t, want, got, key.String())
	}
	_, ok := keyEquivalent(input.KeyLeftShift)
	assert.False(t, ok)
}
