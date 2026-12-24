package kit

import (
	"github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/ui/style"
)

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

// TypedRules are the rules of kit's look that hold typed settings, by component.
func TypedRules() map[string][]style.Ruleset {
	typed := map[string][]style.Ruleset{}
	for _, component := range looks() {
		for _, r := range component.rules {
			if len(r.settings) == 0 {
				continue
			}
			set := style.Rule(r.subjects[0], r.settings...)
			typed[component.name] = append(typed[component.name], set)
		}
	}

	return typed
}
