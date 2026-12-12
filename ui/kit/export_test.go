package kit

import "github.com/lantervale/ember/platform/menu"

// MenuBarFor is MenuBarOf as on macOS when system is set, as elsewhere
// otherwise, whatever the machine running the test.
func MenuBarFor(model *menu.Menu, system bool) *ModelMenuBar {
	return menuBarOf(model, system)
}

// ShortcutOf is shortcutOf, for its test.
func ShortcutOf(chord menu.Chord) string { return shortcutOf(chord) }
