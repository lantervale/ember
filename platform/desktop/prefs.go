package desktop

// syncSystem records what the system decides as a frame begins: each
// window's title bar, the user's preferences, what the system's
// notifications say, whether the display is kept awake, and the
// program's tray and icon.
func (d *driver) syncSystem() {
	for _, n := range d.natives {
		n.syncTitleBar()
	}
	d.syncPreferences()
	d.notes.sync(d.scripted)
	d.awake.sync(d.scripted, len(d.natives) > 0)
	d.shell.sync(d.scripted)
}

// syncPreferences keeps the World's preferences as the system has them,
// read again only when the system says they changed, or, where it says
// nothing, when one of the program's windows gains the focus. A capture or
// a hidden run asks nothing, so it plays the same on any machine, and
// keeps what the program simulates.
func (d *driver) syncPreferences() {
	if d.scripted {
		return
	}
	if systemChanged(d.focusGained()) {
		d.system = systemPreferences()
	}
	d.system.Tell(d.preferences.All())
}

// focusGained reports whether one of the program's windows has the focus
// where none had it the frame before.
func (d *driver) focusGained() bool {
	focused := false
	for _, n := range d.natives {
		focused = focused || n.window.Focused()
	}
	gained := focused && !d.focused
	d.focused = focused
	return gained
}
