package style

import "github.com/lantervale/ember/internal/rules"

// Stylesheet is style rules in the order they are applied. It is shared, never
// changed: many Documents may take one, and it is prepared for them once.
type Stylesheet = rules.Stylesheet

// Sheet is the stylesheet of rules, named name in the warnings it gives. Of two
// rules that weigh the same, the later wins.
//
//go:noinline
func Sheet(name string, rulesets ...Ruleset) Stylesheet {
	return rules.NewStylesheet(name, rulesets...)
}
