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

// Looks are kit's rules, by component.
func Looks() map[string][]style.Ruleset {
	rulesets := map[string][]style.Ruleset{}
	for _, component := range looks() {
		for _, r := range component.rules {
			rulesets[component.name] = append(rulesets[component.name], r.ruleset())
		}
	}

	for _, r := range elementsLook() {
		rulesets["00-elements"] = append(rulesets["00-elements"], r.ruleset())
	}

	return rulesets
}
