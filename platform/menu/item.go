package menu

import (
	"image"

	"github.com/lantervale/ember/input"
)

// Item is one entry of a menu: a command, a submenu or a separator.
type Item struct {
	title     string
	shortcut  *Chord
	action    func()
	disabled  bool
	checked   bool
	separator bool
	submenu   *Menu
	icon      image.Image
	role      Role
	toWindow  bool
	version   uint64
}

// Option sets an item up as NewItem makes it.
type Option func(*Item)

// NewItem is an item titled title, set up by opts.
func NewItem(title string, opts ...Option) *Item {
	it := &Item{title: title}
	for _, opt := range opts {
		opt(it)
	}
	return it
}

// Separator is a line between items, which runs nothing.
func Separator() *Item {
	return &Item{separator: true}
}

// Submenu is an item titled title that opens a menu of items.
func Submenu(title string, items ...*Item) *Item {
	it := &Item{title: title}
	it.submenu = New(title, items...)

	return it
}

// Shortcut runs the item when key is pressed with mods.
func Shortcut(key input.Key, mods ...Mods) Option {
	return func(it *Item) {
		chord := Chord{Key: key}
		for _, m := range mods {
			chord.Mods |= m
		}
		it.shortcut = &chord
	}
}

// KeyToWindow has the item show its shortcut and leave the key to the window in front, which hears it as
// any other: no menu chooses the item by it, macOS's menu bar neither. The program runs the command from
// the key itself, where nothing in the window keeps it, as a browser's page may. Chosen from the menu,
// the item runs its action.
func KeyToWindow() Option {
	return func(it *Item) { it.toWindow = true }
}

// Action is what the item runs when chosen.
func Action(run func()) Option {
	return func(it *Item) { it.action = run }
}

// Disabled shows the item greyed out, running nothing.
func Disabled() Option {
	return func(it *Item) { it.disabled = true }
}

// Checked shows a check beside the item.
func Checked() Option {
	return func(it *Item) { it.checked = true }
}

// Icon shows img beside the item's title, where the system's menu shows
// pictures: a pop-up menu on macOS.
func Icon(img image.Image) Option {
	return func(it *Item) { it.icon = img }
}

// Icon is the picture beside the item's title, nil for none.
func (it *Item) Icon() image.Image { return it.icon }

// Title is the item's title.
func (it *Item) Title() string { return it.title }

// SetTitle changes the item's title.
func (it *Item) SetTitle(title string) {
	if it.title == title {
		return
	}
	it.title = title
	it.version++
}

// Shortcut is the item's chord, false for none.
func (it *Item) Shortcut() (Chord, bool) {
	if it.shortcut == nil {
		return Chord{}, false
	}
	return *it.shortcut, true
}

// KeyGoesToWindow reports whether the item leaves its shortcut to the window (KeyToWindow).
func (it *Item) KeyGoesToWindow() bool { return it.toWindow }

// Disabled reports an item shown greyed out, which runs nothing.
func (it *Item) Disabled() bool { return it.disabled }

// SetDisabled greys the item out or brings it back.
func (it *Item) SetDisabled(disabled bool) {
	if it.disabled == disabled {
		return
	}
	it.disabled = disabled
	it.version++
}

// Checked reports an item shown with a check.
func (it *Item) Checked() bool { return it.checked }

// SetChecked shows a check beside the item or takes it away.
func (it *Item) SetChecked(checked bool) {
	if it.checked == checked {
		return
	}
	it.checked = checked
	it.version++
}

// Separator reports a separator.
func (it *Item) Separator() bool { return it.separator }

// Submenu is the menu the item opens, nil for none.
func (it *Item) Submenu() *Menu { return it.submenu }

// HasAction reports whether the item has an action of its own: one with a
// role and none does what its platform does for the role.
func (it *Item) HasAction() bool { return it.action != nil }

// Activate runs the item's action, as choosing it in a menu or pressing
// its shortcut does, and reports whether it ran: a disabled item, a
// separator and an item without an action run nothing.
func (it *Item) Activate() bool {
	if it.disabled || it.separator || it.action == nil {
		return false
	}
	it.action()

	return true
}
