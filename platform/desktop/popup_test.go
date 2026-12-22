package desktop //nolint:testpackage // maps a menu's items as the system's glue builds them

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
)

func TestAPopUpMenusItemsMapToTheSystemsEntries(t *testing.T) {
	copyItem := menu.NewItem(
		"Copy",
		menu.Shortcut(input.KeyC, menu.Primary),
		menu.Icon(image.NewRGBA(image.Rect(0, 0, 16, 16))),
	)
	paste := menu.NewItem("Paste", menu.Disabled())
	wrap := menu.NewItem("Wrap", menu.Checked())
	nearer := menu.NewItem("Nearer")
	items := []*menu.Item{
		copyItem,
		paste,
		menu.Separator(),
		menu.Submenu("Zoom", nearer),
		wrap,
	}

	entries, tagged := popEntries(items)

	require.Len(t, entries, 5)
	assert.Equal(t, "Copy", entries[0].title)
	assert.Equal(t, "c", entries[0].key, "the key equivalent shown")
	assert.Equal(t, commandMask, entries[0].mods)
	assert.Equal(t, "Ctrl+C", entries[0].shortcut, "as a Windows menu writes it")
	assert.NotEmpty(t, entries[0].icon, "the icon as PNG")
	assert.True(t, entries[1].disabled)
	assert.True(t, entries[2].separator)
	assert.Equal(t, -1, entries[3].tag, "a submenu's item only opens it")
	require.Len(t, entries[3].submenu, 1)
	assert.Equal(t, "Nearer", entries[3].submenu[0].title)
	assert.True(t, entries[4].checked)
	assert.Empty(t, entries[4].icon)

	assert.Same(t, copyItem, chosenOf(entries[0].tag, tagged))
	assert.Same(t, nearer, chosenOf(entries[3].submenu[0].tag, tagged))
	assert.Same(t, wrap, chosenOf(entries[4].tag, tagged))
	assert.Nil(t, chosenOf(-1, tagged), "dismissed")
	assert.Nil(t, chosenOf(len(tagged), tagged))
}

func TestAWindowsShortcutReadsAsItsMenuWritesIt(t *testing.T) {
	redo := menu.Chord{Key: input.KeyZ, Mods: menu.Primary | menu.Shift}

	assert.Equal(t, "Ctrl+Shift+Z", shortcutLabel(redo))
}

func TestAHiddenRunPopsUpNoMenuOfTheSystems(t *testing.T) {
	scripted := &native{scripted: true}
	shown := &native{}
	p := &platform.PopUp{}

	assert.False(t, scripted.PopUpMenu(p), "a hidden run or a capture: the program draws its own")
	assert.Equal(t, canPopUp, shown.PopUpMenu(p))
	if canPopUp {
		assert.Equal(t, []*platform.PopUp{p}, shown.popUps, "kept for the loop to show between frames")
	}
}

func TestAfterAPopUpTheInputLetsGoOfWhatTheHandLetGo(t *testing.T) {
	var in input.State
	feed := inputfeed.Of(&in)
	in.SetKey(input.KeyLeftControl, true)
	in.SetKey(input.KeyLeftShift, true)
	in.SetMouseButton(input.MouseRight, true)
	feed.BeginFrame()
	feed.CaptureKeyboard()
	stillHeld := func(k input.Key) bool { return k == input.KeyLeftShift }
	nothingDown := func(input.MouseButton) bool { return false }

	settleAfterPopUp(&in, stillHeld, nothingDown)
	feed.BeginFrame()

	released := !feed.RawDown(int(input.KeyLeftControl))
	assert.True(t, released, "Control let go while the menu held the events, seen past a field's capture")
	assert.True(t, feed.RawDown(int(input.KeyLeftShift)), "Shift still held")
	assert.False(t, in.Down(input.MouseRight), "the menu took the right button's release")
}
