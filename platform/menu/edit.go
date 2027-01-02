package menu

import "github.com/lantervale/ember/input"

// Role is a standard command, which each platform does its own way: an
// item with a role and no action does what its platform does for it, as
// a Mac's Edit menu presses Command-C into the window in front for Copy.
type Role uint8

// The roles of the standard Edit menu, and About, which says what the program is: macOS has it at the top of the
// program's own menu, in place of the standard one, wherever the program puts it among its menus. With no action it
// opens the system's standard panel there, and is greyed out in a bar the window draws.
const (
	NoRole Role = iota
	Undo
	Redo
	Cut
	Copy
	Paste
	SelectAll
	About
)

// EditTitle is the title of the Edit menu.
const EditTitle = "Edit"

const fileTitle = "File"

// WithRole gives the item a standard command's role.
func WithRole(role Role) Option {
	return func(it *Item) { it.role = role }
}

// Role is the item's standard command, NoRole for none.
func (it *Item) Role() Role { return it.role }

// StandardEdit are the items of the standard Edit menu: Undo, Redo, Cut,
// Copy, Paste and Select All, each with its role and shortcut, made anew.
func StandardEdit() []*Item {
	return []*Item{
		NewItem("Undo", WithRole(Undo), Shortcut(input.KeyZ, Primary)),
		NewItem("Redo", WithRole(Redo), Shortcut(input.KeyZ, Primary, Shift)),
		Separator(),
		NewItem("Cut", WithRole(Cut), Shortcut(input.KeyX, Primary)),
		NewItem("Copy", WithRole(Copy), Shortcut(input.KeyC, Primary)),
		NewItem("Paste", WithRole(Paste), Shortcut(input.KeyV, Primary)),
		NewItem("Select All", WithRole(SelectAll), Shortcut(input.KeyA, Primary)),
	}
}

// Bar is the menu bar showing program, its menus or nil: program's
// top-level items that hold a menu, with the standard Edit menu. A program
// with an Edit menu of its own keeps it where it is, the standard items
// first, then a separator and the program's; one of the program's titled
// as a standard item takes that item's place. Otherwise the standard Edit
// menu goes right after File, or first without a File.
func Bar(program *Menu) []*Item {
	var menus []*Item
	if program != nil {
		menus = program.Items()
	}

	bar := make([]*Item, 0, len(menus)+1)
	at := 0
	merged := false
	for _, it := range menus {
		if it.submenu == nil {
			continue
		}
		if it.title == EditTitle {
			it = editWith(it.submenu.items)
			merged = true
		}
		bar = append(bar, it)
		if it.title == fileTitle {
			at = len(bar)
		}
	}
	if merged {
		return bar
	}

	edit := editWith(nil)
	bar = append(bar, nil)
	copy(bar[at+1:], bar[at:])
	bar[at] = edit

	return bar
}

// editWith is an Edit menu of the standard items, then a separator and
// own, the standard items titled as one of own left out.
func editWith(own []*Item) *Item {
	taken := make(map[string]bool, len(own))
	for _, it := range own {
		taken[it.title] = true
	}

	var items []*Item
	for _, it := range StandardEdit() {
		if taken[it.title] {
			continue
		}
		items = appendItem(items, it)
	}
	if len(own) > 0 {
		items = appendItem(items, Separator())
	}
	for _, it := range own {
		items = appendItem(items, it)
	}
	items = trimSeparators(items)

	return Submenu(EditTitle, items...)
}

// appendItem appends it to items, but not a separator after a separator.
func appendItem(items []*Item, it *Item) []*Item {
	if it.separator && len(items) > 0 && items[len(items)-1].separator {
		return items
	}
	return append(items, it)
}

// trimSeparators are items without a separator at either end.
func trimSeparators(items []*Item) []*Item {
	for len(items) > 0 && items[0].separator {
		items = items[1:]
	}
	for len(items) > 0 && items[len(items)-1].separator {
		items = items[:len(items)-1]
	}
	return items
}
