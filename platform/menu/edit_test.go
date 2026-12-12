package menu_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform/menu"
)

// titles are the titles of items, a separator written "-".
func titles(items []*menu.Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Title()
		if it.Separator() {
			out[i] = "-"
		}
	}
	return out
}

func TestTheStandardEditMenuHasItsRolesAndShortcuts(t *testing.T) {
	edit := menu.StandardEdit()

	want := []string{"Undo", "Redo", "-", "Cut", "Copy", "Paste", "Select All"}
	assert.Equal(t, want, titles(edit))
	copyItem := edit[4]
	assert.Equal(t, menu.Copy, copyItem.Role())
	chord, ok := copyItem.Shortcut()
	require.True(t, ok)
	assert.Equal(t, menu.Chord{Key: input.KeyC, Mods: menu.Primary}, chord)
	redo, _ := edit[1].Shortcut()
	assert.Equal(t, menu.Chord{Key: input.KeyZ, Mods: menu.Primary | menu.Shift}, redo)
	assert.False(t, copyItem.Activate(), "a role runs what the platform does, not an action")
	assert.Equal(t, menu.NoRole, menu.NewItem("Find").Role())
}

// The standard Edit menu goes right after File, the Mac order, or first
// without a File.
func TestTheStandardEditMenuGoesAfterFile(t *testing.T) {
	program := menu.New("",
		menu.Submenu("File"),
		menu.Submenu("View"),
		menu.Submenu("Help"),
	)
	noFile := menu.New("",
		menu.Submenu("View"),
	)

	assert.Equal(t, []string{"File", "Edit", "View", "Help"}, titles(menu.Bar(program)))
	assert.Equal(t, []string{"Edit", "View"}, titles(menu.Bar(noFile)))
	assert.Equal(t, []string{"Edit"}, titles(menu.Bar(nil)))
}

// A program's Edit menu keeps its place and adds to the standard items,
// past a separator; an item of the program's titled as a standard one
// takes its place.
func TestAProgramsEditMenuAddsToTheStandardOne(t *testing.T) {
	find := menu.NewItem("Find…", menu.Shortcut(input.KeyF, menu.Primary))
	undo := menu.NewItem("Undo", menu.Action(func() {}))
	program := menu.New("",
		menu.Submenu("View"),
		menu.Submenu("Edit",
			undo,
			find,
		),
	)

	bar := menu.Bar(program)

	assert.Equal(t, []string{"View", "Edit"}, titles(bar))
	edit := bar[1].Submenu().Items()
	want := []string{"Redo", "-", "Cut", "Copy", "Paste", "Select All", "-", "Undo", "Find…"}
	assert.Equal(t, want, titles(edit))
	assert.Same(t, undo, edit[7])
	assert.Same(t, find, edit[8])
}

// A program's top-level item without a submenu is not a menu of the bar.
func TestTheBarHoldsOnlyMenus(t *testing.T) {
	program := menu.New("",
		menu.NewItem("Loose"),
		menu.Submenu("File"),
	)

	assert.Equal(t, []string{"File", "Edit"}, titles(menu.Bar(program)))
}
