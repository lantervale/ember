//go:build !darwin

package desktop

// menusBeforeInit does nothing off macOS: there the window draws its menus
// itself, through kit.MenuBarOf.
func menusBeforeInit() {}

// showMenus does nothing off macOS, where no menu bar is the system's.
func (d *driver) showMenus() {}

// menusAfterInit does nothing off macOS.
func menusAfterInit() {}
