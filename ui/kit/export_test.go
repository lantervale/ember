package kit

import "github.com/lantervale/ember/platform/menu"

// MenuBarFor is MenuBarOf as on macOS when system is set, as elsewhere
// otherwise, whatever the machine running the test.
func MenuBarFor(model *menu.Menu, system bool) *ModelMenuBar {
	return menuBarOf(model, system)
}

// ShortcutOf is shortcutOf, for its test.
func ShortcutOf(chord menu.Chord) string { return shortcutOf(chord) }

// LooksInGo is the text of each component's rules written in Go, by name.
func LooksInGo() map[string]string {
	texts := map[string]string{}
	for _, component := range looks() {
		texts[component.name] = textOf(component.rules)
	}

	return texts
}
