package style

import (
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
)

// Declaration is one property and the value given to it.
type Declaration = rules.Declaration

// Setting is what Rule takes: a Declaration, or a Group of them.
type Setting = rules.Setting

// Group is several declarations given to a rule as one, in their order: what a
// shorthand gives, or what several rules share.
type Group = rules.Group

// Ruleset is a style rule: the declarations it gives the elements its selectors
// designate. Also, While and When each give another, and leave the first as it was.
type Ruleset = rules.Rule

// Rule gives the elements subject designates the settings. Of two settings of
// one property, the later wins. A property a pseudo-element does not take is
// dropped, with a warning, by the sheet the rule is given to.
//
//go:noinline
func Rule(subject selector.Subject, settings ...Setting) Ruleset {
	var declarations []Declaration
	for _, s := range settings {
		declarations = append(declarations, s.Settings()...)
	}

	alone := rules.NewRule(rules.RuleParts{Declarations: declarations})

	return alone.Also(subject)
}

// Look is the look of its control a rule holds in (Ruleset.While), by the
// element's computed appearance. Such a rule weighs a class more than its
// selectors, as one asking for a state does.
type Look = rules.Look

const (
	// AnyLook is a rule that holds whatever the look, as one without While.
	AnyLook = rules.AnyLook
	// NativeLook is a control drawing its own look: its appearance is not none.
	NativeLook = rules.NativeLook
	// BaseSelectLook is a select of appearance base-select.
	BaseSelectLook = rules.BaseSelectLook
)
