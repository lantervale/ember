package rules

import (
	"github.com/lantervale/ember/ui/internal/conditions"
	"github.com/lantervale/ember/ui/internal/selectors"
)

// Rule is a style rule: the declarations it gives the elements one of its
// selectors matches, while what it stands in holds for them.
type Rule struct {
	parts RuleParts
}

// RuleParts are what a Rule is made of.
type RuleParts struct {
	// Selectors are in the order written; each has its own weight.
	Selectors    []selectors.Selector
	Declarations []Declaration
	// Pos is where it stands in its sheet.
	Pos Pos
	// Containers are the @container rules it stands in, the outermost first.
	Containers []*conditions.ContainerRule
	// Scope is the innermost @scope rule it stands in, nil for none.
	Scope *Scope
	// Starting is set in an @starting-style rule.
	Starting bool
}

// NewRule is the rule made of parts.
func NewRule(parts RuleParts) Rule { return Rule{parts: parts} }

// Selectors are its selectors, in the order written.
func (r *Rule) Selectors() []selectors.Selector { return r.parts.Selectors }

// Declarations are its declarations, in the order written.
func (r *Rule) Declarations() []Declaration { return r.parts.Declarations }

// Pos is where it stands in its sheet.
func (r *Rule) Pos() Pos { return r.parts.Pos }

// Containers are the @container rules it stands in, the outermost first: it
// applies to an element while they all hold for it.
func (r *Rule) Containers() []*conditions.ContainerRule { return r.parts.Containers }

// Scope is the innermost @scope rule it stands in, nil for none: it applies to
// an element in the scope of one of that rule's roots.
func (r *Rule) Scope() *Scope { return r.parts.Scope }

// Starting reports whether it stands in an @starting-style rule: it then applies
// only to the style a transition starts from where an element had none.
func (r *Rule) Starting() bool { return r.parts.Starting }
