package rules

import (
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/selectors"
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
	// Look is the look of its control it holds in.
	Look Look
	// Condition is what a rule written in Go asks of the medium, nil for nothing.
	Condition *conditions.Condition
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

// Look is the look of its control it holds in, AnyLook for whatever look.
func (r *Rule) Look() Look { return r.parts.Look }

// Condition is what it asks of the medium (When), nil for a rule that asks nothing and
// for one read from a text, whose sheet holds its @media rules.
func (r *Rule) Condition() *conditions.Condition { return r.parts.Condition }

// Also is r for the subjects too, each with a weight of its own.
func (r Rule) Also(subjects ...selectors.Subject) Rule {
	all := make([]selectors.Selector, 0, len(r.parts.Selectors)+len(subjects))
	all = append(all, r.parts.Selectors...)
	for _, s := range subjects {
		all = append(all, selectors.Of(s))
	}
	r.parts.Selectors = all

	return r
}

// Weight is what sel, one of its selectors, weighs in the cascade: a class more
// than its own weight for a rule of a look, as a state of the control would.
func (r *Rule) Weight(sel selectors.Selector) selectors.Specificity {
	weight := sel.Specificity()
	if r.parts.Look != AnyLook {
		weight[1]++
	}

	return weight
}

// While is r holding only in look, and weighing a class more.
func (r Rule) While(look Look) Rule {
	r.parts.Look = look

	return r
}

// When is r holding only while condition does for the medium its Document is shown on. It
// adds nothing to the rule's weight. A rule given two holds while both do.
func (r Rule) When(condition conditions.Condition) Rule {
	if r.parts.Condition != nil {
		condition = conditions.All(*r.parts.Condition, condition)
	}
	r.parts.Condition = &condition

	return r
}

// WithDeclarations is r with declarations in place of its own.
func (r Rule) WithDeclarations(declarations []Declaration) Rule {
	r.parts.Declarations = declarations

	return r
}
