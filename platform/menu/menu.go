// Package menu describes a program's own menus: menus of items, each with
// a title, a shortcut, an action, enabled or not and checked or not,
// separators and submenus. It is plain Go and draws nothing: the macOS
// menu bar, a bar in the window, the tray and the Dock each show the same
// description their own way.
//
// A program's menu bar is a Menu whose items each hold a submenu, its
// title the menu's name in the bar.
package menu

// Menu is a list of items under a title.
type Menu struct {
	title   string
	items   []*Item
	version uint64
}

// New is a menu of items under title.
func New(title string, items ...*Item) *Menu {
	return &Menu{title: title, items: items}
}

// Title is the menu's title.
func (m *Menu) Title() string { return m.title }

// Items are the menu's items, in order: the slice is the menu's own, to
// read and not to change.
func (m *Menu) Items() []*Item { return m.items }

// Append adds items at the menu's end.
func (m *Menu) Append(items ...*Item) {
	m.items = append(m.items, items...)
	m.version++
}

// Version rises whenever the menu changes, or an item or a submenu in it
// does: what shows the menu draws it again when its Version is not the one
// it drew.
func (m *Menu) Version() uint64 {
	sum := m.version
	for _, it := range m.items {
		sum += it.version
		if it.submenu != nil {
			sum += it.submenu.Version()
		}
	}
	return sum
}

// ItemFor is the item whose shortcut is chord, in the menu or its
// submenus, false for none. A disabled item still owns its shortcut, which
// then runs nothing.
func (m *Menu) ItemFor(chord Chord) (*Item, bool) {
	for _, it := range m.items {
		if it.shortcut != nil && *it.shortcut == chord {
			return it, true
		}
		if it.submenu == nil {
			continue
		}
		if found, ok := it.submenu.ItemFor(chord); ok {
			return found, true
		}
	}
	return nil, false
}
