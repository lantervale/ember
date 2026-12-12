package menu_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform/menu"
)

// fileMenu is a bar with a File menu: Open with a shortcut and an action
// counting its runs, a separator, a Recent submenu, and Save, disabled.
func fileMenu(opened *int) (*menu.Menu, *menu.Item, *menu.Item) {
	open := menu.NewItem("Open…",
		menu.Shortcut(input.KeyO, menu.Primary),
		menu.Action(func() { *opened++ }),
	)
	save := menu.NewItem("Save",
		menu.Shortcut(input.KeyS, menu.Primary),
		menu.Disabled(),
	)
	recent := menu.Submenu("Recent",
		menu.NewItem("notes.txt"),
	)
	file := menu.Submenu("File",
		open,
		menu.Separator(),
		recent,
		save,
	)
	bar := menu.New("", file)

	return bar, open, save
}

func TestAMenuHoldsItsItemsAsBuilt(t *testing.T) {
	var opened int
	bar, open, save := fileMenu(&opened)

	require.Len(t, bar.Items(), 1)
	file := bar.Items()[0]
	assert.Equal(t, "File", file.Title())
	require.NotNil(t, file.Submenu())
	items := file.Submenu().Items()
	require.Len(t, items, 4)
	assert.Same(t, open, items[0])
	assert.True(t, items[1].Separator())
	assert.Equal(t, "Recent", items[2].Title())
	assert.Equal(t, "notes.txt", items[2].Submenu().Items()[0].Title())
	assert.Same(t, save, items[3])

	chord, ok := open.Shortcut()
	assert.True(t, ok)
	assert.Equal(t, menu.Chord{Key: input.KeyO, Mods: menu.Primary}, chord)
	assert.False(t, open.Disabled())
	assert.True(t, save.Disabled())
	_, ok = items[2].Shortcut()
	assert.False(t, ok, "Recent has no shortcut")
}

func TestAnItemsActionRunsOnceAndNotWhileDisabled(t *testing.T) {
	var opened int
	_, open, save := fileMenu(&opened)

	assert.True(t, open.Activate())
	assert.Equal(t, 1, opened)

	open.SetDisabled(true)
	assert.False(t, open.Activate(), "a disabled item runs nothing")
	assert.Equal(t, 1, opened)
	assert.False(t, save.Activate(), "an item with no action runs nothing")
	assert.False(t, menu.Separator().Activate())
}

func TestAnItemTellsWhetherItHasAnAction(t *testing.T) {
	var opened int
	_, open, save := fileMenu(&opened)

	assert.True(t, open.HasAction())
	open.SetDisabled(true)
	assert.True(t, open.HasAction(), "a disabled item keeps its action")
	assert.False(t, save.HasAction())
}

func TestTheVersionRisesWithAnyChangeInTheTree(t *testing.T) {
	var opened int
	bar, open, save := fileMenu(&opened)
	recent := bar.Items()[0].Submenu().Items()[2]
	before := bar.Version()

	open.SetChecked(true)
	afterChecked := bar.Version()
	save.SetDisabled(false)
	afterEnabled := bar.Version()
	recent.SetTitle("Open Recent")
	afterTitle := bar.Version()
	recent.Submenu().Append(menu.NewItem("todo.txt"))
	afterAppend := bar.Version()

	assert.Greater(t, afterChecked, before, "checked")
	assert.Greater(t, afterEnabled, afterChecked, "enabled")
	assert.Greater(t, afterTitle, afterEnabled, "title")
	assert.Greater(t, afterAppend, afterTitle, "an item appended to a submenu")
	assert.True(t, open.Checked())

	open.SetChecked(true)
	assert.Equal(t, afterAppend, bar.Version(), "setting what is already set changes nothing")
}

func TestAChordFindsTheItemItBelongsTo(t *testing.T) {
	var opened int
	bar, open, save := fileMenu(&opened)

	found, ok := bar.ItemFor(menu.Chord{Key: input.KeyO, Mods: menu.Primary})
	assert.True(t, ok)
	assert.Same(t, open, found)

	found, ok = bar.ItemFor(menu.Chord{Key: input.KeyS, Mods: menu.Primary})
	assert.True(t, ok, "a disabled item still owns its shortcut")
	assert.Same(t, save, found)

	_, ok = bar.ItemFor(menu.Chord{Key: input.KeyO, Mods: menu.Primary | menu.Shift})
	assert.False(t, ok, "other modifiers are another chord")
}

func TestAChordReadsAsItsModifiersThenItsKey(t *testing.T) {
	chord := menu.Chord{Key: input.KeyS, Mods: menu.Primary | menu.Shift}

	assert.Equal(t, "Primary+Shift+S", chord.String())
}
