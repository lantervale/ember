package kit_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/ui"
)

// editorMenus are a File menu with Open, counting its runs, and Save,
// disabled, and a View menu with Grid, checked.
func editorMenus(opened *int) (*menu.Menu, *menu.Item, *menu.Item) {
	open := menu.NewItem("Open…",
		menu.Shortcut(input.KeyO, menu.Primary),
		menu.Action(func() { *opened++ }),
	)
	save := menu.NewItem("Save",
		menu.Shortcut(input.KeyS, menu.Primary),
		menu.Disabled(),
	)
	grid := menu.NewItem("Grid",
		menu.Checked(),
	)
	model := menu.New("",
		menu.Submenu("File",
			open,
			menu.Separator(),
			save,
		),
		menu.Submenu("View",
			grid,
		),
	)

	return model, save, grid
}

// shownBar shows the model's bar as drawn off macOS, its system added.
func shownBar(t *testing.T, model *menu.Menu) *shown {
	t.Helper()
	bar := kit.MenuBarFor(model, false)
	s := show(t, bar.Node())
	s.w.AddSystems(bar)

	return s
}

// titled is the node labelled title under n.
func titled(t *testing.T, n *ui.Node, title string) *ui.Node {
	t.Helper()
	var found *ui.Node
	for c := range n.Descendants() {
		if label, _ := c.Attr("aria-label"); label == title {
			found = c
			break
		}
	}
	require.NotNil(t, found, "no %q", title)

	return found
}

// barItem is the bar's title reading title.
func barItem(t *testing.T, s *shown, title string) *ui.Node {
	t.Helper()
	var found *ui.Node
	for n := range s.doc.Body().Descendants() {
		if n.HasClass("kit-menu-bar-item") && n.Children()[0].Text() == title {
			found = n
			break
		}
	}
	require.NotNil(t, found, "no bar title %q", title)

	return found
}

func barTitles(s *shown) []string {
	var out []string
	for n := range s.doc.Body().Descendants() {
		if n.HasClass("kit-menu-bar-item") {
			out = append(out, n.Children()[0].Text())
		}
	}
	return out
}

func TestAMenuBarOfAModelShowsItsMenusWithEdit(t *testing.T) {
	var opened int
	model, save, grid := editorMenus(&opened)

	s := shownBar(t, model)

	assert.Equal(t, []string{"File", "Edit", "View"}, barTitles(s))
	body := s.doc.Body()
	saveNode := titled(t, body, save.Title())
	disabled, _ := saveNode.Attr("aria-disabled")
	assert.Equal(t, "true", disabled)
	keys, _ := titled(t, body, "Open…").Attr("aria-keyshortcuts")
	assert.Equal(t, "Cmd+O", keys)
	assert.True(t, s.doc.Checked(titled(t, body, grid.Title())))
	titled(t, body, "Select All")
}

// Choosing an item runs it once, by a click or by its shortcut.
func TestAModelItemRunsOnceByClickOrShortcut(t *testing.T) {
	var opened int
	model, _, _ := editorMenus(&opened)
	s := shownBar(t, model)
	body := s.doc.Body()

	s.click(barItem(t, s, "File"))
	s.click(titled(t, body, "Open…"))
	assert.Equal(t, 1, opened)

	cmd := input.KeyLeftControl
	if runtime.GOOS == "darwin" {
		cmd = input.KeyLeftSuper
	}
	s.in.SetKey(cmd, true)
	s.key(input.KeyO)
	s.in.SetKey(cmd, false)
	s.frames(2)
	assert.Equal(t, 2, opened)
}

// The bar follows the model: an item the program greys out or checks
// shows so the next frame.
func TestAModelMenuBarFollowsTheModel(t *testing.T) {
	var opened int
	model, save, grid := editorMenus(&opened)
	s := shownBar(t, model)

	save.SetDisabled(false)
	grid.SetChecked(false)
	s.frames(2)

	body := s.doc.Body()
	_, disabled := titled(t, body, "Save").Attr("aria-disabled")
	assert.False(t, disabled)
	assert.False(t, s.doc.Checked(titled(t, body, "Grid")))
}

// On macOS the system's bar shows the menus: the window's is empty and
// hidden, so no shortcut runs twice.
func TestAModelMenuBarIsHiddenUnderTheSystemsBar(t *testing.T) {
	var opened int
	model, _, _ := editorMenus(&opened)

	bar := kit.MenuBarFor(model, true)

	_, hidden := bar.Node().Attr("hidden")
	assert.True(t, hidden)
	assert.Empty(t, bar.Node().Children())
}

func TestAChordIsWrittenAsAShortcut(t *testing.T) {
	chord := menu.Chord{Key: input.KeyZ, Mods: menu.Primary | menu.Shift}
	plain := menu.Chord{Key: input.KeyF5}

	assert.Equal(t, "Cmd+Shift+Z", kit.ShortcutOf(chord))
	assert.Equal(t, "F5", kit.ShortcutOf(plain))
}

// A standard Edit item clicked edits the text field the menus took the
// focus from; one the program gave an action runs that instead.
func TestAModelEditItemEditsTheFieldTheMenusTookTheFocusFrom(t *testing.T) {
	var pasted int
	ownPaste := menu.NewItem("Paste",
		menu.WithRole(menu.Paste),
		menu.Action(func() { pasted++ }),
	)
	model := menu.New("",
		menu.Submenu("Edit",
			ownPaste,
		),
	)
	bar := kit.MenuBarFor(model, false)
	field := html.Input(css.Style("display: block; margin-top: 200px"))
	s := show(t, bar.Node(), field)
	s.w.AddSystems(bar)
	body := s.doc.Body()
	s.doc.Focus(field)
	s.doc.SetValue(field, "hello")
	s.doc.SetSelectionRange(field, 0, 5)
	s.frames(1)

	s.click(barItem(t, s, "Edit"))
	s.click(titled(t, body, "Copy"))
	assert.Equal(t, "hello", s.win.Clipboard())
	assert.True(t, s.doc.Focused(field), "the field has the focus back")

	s.click(barItem(t, s, "Edit"))
	s.click(titled(t, body, "Paste"))
	assert.Equal(t, 1, pasted, "the program's Paste runs")
	assert.Equal(t, "hello", s.doc.Value(field), "and the field is left as it was")
}

func TestAModelItemThatLeavesItsKeyToTheWindowShowsItAndRunsByAClick(t *testing.T) {
	found := 0
	model := menu.New("",
		menu.Submenu("Page",
			menu.NewItem("Find",
				menu.Shortcut(input.KeyF1),
				menu.KeyToWindow(),
				menu.Action(func() { found++ }),
			),
		),
	)
	s := shownBar(t, model)
	find := titled(t, s.doc.Body(), "Find")

	s.key(input.KeyF1)
	s.frames(2)
	assert.Zero(t, found, "the key is the window's")
	assert.Contains(t, find.Text(), "F1")

	s.click(barItem(t, s, "Page"))
	s.click(find)
	assert.Equal(t, 1, found)
}

// About stays where the program put it in the window's bar. With no action there is nothing for it to do.
func TestAnAboutItemStaysInItsMenuAndIsGreyWithoutAnAction(t *testing.T) {
	var opened int
	model := menu.New("",
		menu.Submenu("Help",
			menu.NewItem("About this light", menu.WithRole(menu.About), menu.Action(func() { opened++ })),
			menu.NewItem("About nothing", menu.WithRole(menu.About)),
		),
	)

	s := shownBar(t, model)

	assert.Equal(t, []string{"Edit", "Help"}, barTitles(s))
	body := s.doc.Body()
	_, grey := titled(t, body, "About this light").Attr("aria-disabled")
	assert.False(t, grey)
	disabled, _ := titled(t, body, "About nothing").Attr("aria-disabled")
	assert.Equal(t, "true", disabled)

	s.click(barItem(t, s, "Help"))
	s.click(titled(t, body, "About this light"))
	assert.Equal(t, 1, opened)
}
