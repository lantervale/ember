package kit

import (
	"runtime"
	"strings"

	"github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// ModelMenuBar is a MenuBar drawn from a menu model, the one
// platform.Menus gives a window.
type ModelMenuBar struct {
	model   *menu.Menu
	node    *ui.Node
	version uint64
	// system is set on macOS, where the system's bar shows the menus.
	system bool
}

// MenuBarOf is a MenuBar of model's menus as menu.Bar gives them, the
// standard Edit menu among them. Its Node goes in the Document; added to
// the World as a system, it is drawn again whenever model's Version
// changes, so an item the program greys out or checks shows so. Choosing
// an item, or pressing its shortcut, runs it through Item.Activate; a
// standard Edit item without an action edits the text field the menus
// took the focus from (ui.Edits), its shortcut the focused field. On
// macOS, where the window's menus show in the system's bar, the bar is
// empty and hidden, so a shortcut runs once.
func MenuBarOf(model *menu.Menu) *ModelMenuBar {
	return menuBarOf(model, runtime.GOOS == "darwin")
}

func menuBarOf(model *menu.Menu, system bool) *ModelMenuBar {
	b := &ModelMenuBar{
		model:  model,
		node:   MenuBar(),
		system: system,
	}
	if system {
		b.node.SetAttr("hidden", "")
		return b
	}
	b.build()

	return b
}

// Node is the bar, to append to a Document.
func (b *ModelMenuBar) Node() *ui.Node { return b.node }

// Update draws the bar again when the model changed since it was drawn.
func (b *ModelMenuBar) Update(world.Frame) {
	if b.system || b.model.Version() == b.version {
		return
	}
	b.build()
}

// build makes the bar's items anew from the model.
func (b *ModelMenuBar) build() {
	for _, old := range b.node.Children() {
		old.Remove()
	}
	for _, it := range menu.Bar(b.model) {
		items := modelItems(it.Submenu().Items())
		title := MenuBarItem(it.Title(), Menu(items...))
		b.node.Append(title)
	}
	b.version = b.model.Version()
}

// modelItems are the kit nodes of items, their submenus within.
func modelItems(items []*menu.Item) []*ui.Node {
	out := make([]*ui.Node, 0, len(items))
	for _, it := range items {
		out = append(out, modelItem(it))
	}
	return out
}

// modelItem is the kit node of it: a separator, a submenu, a check item
// or an item, choosing it running it.
func modelItem(it *menu.Item) *ui.Node {
	if it.Separator() {
		return Separator()
	}
	if sub := it.Submenu(); sub != nil {
		return SubMenu(it.Title(), modelItems(sub.Items())...)
	}

	args := []ui.Arg{
		ui.OnClick(func() { it.Activate() }),
	}
	if chord, ok := it.Shortcut(); ok {
		args = append(args, shortcutArg(chord, it.KeyGoesToWindow()))
	}
	if edit, ok := fieldEdits[it.Role()]; ok && !it.HasAction() {
		args = append(args, ui.Edits(edit))
	}
	// a window has no standard About panel to open
	idle := it.Role() == menu.About && !it.HasAction()
	if it.Disabled() || idle {
		args = append(args, ui.Attr("aria-disabled", "true"))
	}
	if it.Checked() {
		return CheckMenuItem(it.Title(), true, args...)
	}
	return MenuItem(it.Title(), args...)
}

// shortcutArg has an item show chord and be chosen by it, or show it alone where the key goes to the window.
func shortcutArg(chord menu.Chord, toWindow bool) ui.Arg {
	keys := shortcutOf(chord)
	if toWindow {
		return shownShortcut(keys)
	}

	return Shortcut(keys)
}

// fieldEdits are the edits the standard Edit menu's roles make to the
// text field the menus took the focus from.
//
//nolint:gochecknoglobals,exhaustive // lookup table of the edit roles, NoRole none
var fieldEdits = map[menu.Role]ui.FieldEdit{
	menu.Undo:      ui.EditUndo,
	menu.Redo:      ui.EditRedo,
	menu.Cut:       ui.EditCut,
	menu.Copy:      ui.EditCopy,
	menu.Paste:     ui.EditPaste,
	menu.SelectAll: ui.EditSelectAll,
}

// shortcutOf is chord as Shortcut writes it, such as "Cmd+Shift+Z".
func shortcutOf(chord menu.Chord) string {
	var parts []string
	for _, m := range []struct {
		mod  menu.Mods
		name string
	}{
		{menu.Primary, "Cmd"},
		{menu.Control, "Control"},
		{menu.Alt, "Alt"},
		{menu.Shift, "Shift"},
	} {
		if chord.Mods&m.mod != 0 {
			parts = append(parts, m.name)
		}
	}
	parts = append(parts, chord.Key.String())

	return strings.Join(parts, "+")
}
