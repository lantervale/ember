package platform

import "github.com/lantervale/ember/platform/menu"

// Menus are the program's own menus while the window is the one in front:
// a menu whose items each open a menu, as File, Edit and View. On macOS
// they show in the system's top bar, past the program's own menu and
// before the Window menu; elsewhere kit.MenuBarOf draws them in the
// window. A program without menus keeps the system's own bar on macOS.
func Menus(m *menu.Menu) Option { return func(o *options) { o.menus = m } }

// Menus are the window's menus, nil for none.
func (w *Window) Menus() *menu.Menu { return w.opts.menus }

// SetMenus puts m in the place of the window's menus; nil takes them away.
// What changes inside a menu (an item checked, greyed out, added) shows
// without it, by the menu's Version.
func (w *Window) SetMenus(m *menu.Menu) { w.opts.menus = m }
