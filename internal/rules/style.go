package rules

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
)

// Style is settings many elements take as one, those of its conditions on each element
// while they hold. It is made once and never changed, and an element given it keeps the
// Style itself: elements alike are answered by the same declarations, and share the style
// computed from them (decision 0321).
type Style struct {
	parts     []Conditional
	variables []*Variable

	once    sync.Once
	indexed any
}

// Conditional is the declarations a Style gives an element that is all its Condition asks.
type Conditional struct {
	Condition    Condition
	Declarations []*Declaration
}

// Condition is what an element itself is asked for: to be in State, and to match each
// selector of Is, which reads nothing but the element and its place among its siblings.
// A change of either has the element styled again without a rule to ask for it. The zero
// value holds on every element.
type Condition struct {
	State dom.State
	Is    []selectors.Selector
}

// Holds reports whether n is what c asks.
func (c Condition) Holds(n *dom.Node) bool {
	if !n.State().Has(c.State) {
		return false
	}
	for _, s := range c.Is {
		if !s.Matches(n) {
			return false
		}
	}

	return true
}

// and is c and other together.
func (c Condition) and(other Condition) Condition {
	return Condition{
		State: c.State | other.State,
		Is:    slices.Concat(c.Is, other.Is),
	}
}

// Part is what a Style is made of: a Setting, what holds While, or another Style.
type Part interface {
	// StyleParts are its declarations with what they ask of the element, in the
	// order they are applied.
	StyleParts() []Conditional
}

// Conditionals are declarations with what they ask of the element, in the order they
// are applied.
type Conditionals []Conditional

// StyleParts are c.
func (c Conditionals) StyleParts() []Conditional { return c }

// While is parts holding where condition does, over what they ask themselves.
func While(condition Condition, parts ...Part) Conditionals {
	var held Conditionals
	for _, part := range parts {
		for _, c := range part.StyleParts() {
			c.Condition = condition.and(c.Condition)
			held = append(held, c)
		}
	}

	return held
}

// NewStyle is the Style of parts: of two declarations of a property that both hold, the
// later wins.
func NewStyle(parts ...Part) *Style {
	s := &Style{}
	for _, part := range parts {
		for _, c := range part.StyleParts() {
			s.add(c)
		}
	}

	return s
}

// add puts c after the parts of s, in the last one where both ask nothing.
func (s *Style) add(c Conditional) {
	for _, d := range c.Declarations {
		s.variables = append(s.variables, d.Variables()...)
	}

	last := len(s.parts) - 1
	if last >= 0 && s.parts[last].always() && c.always() {
		s.parts[last].Declarations = append(s.parts[last].Declarations, c.Declarations...)

		return
	}
	s.parts = append(s.parts, Conditional{
		Condition:    c.Condition,
		Declarations: slices.Clone(c.Declarations),
	})
}

// always reports whether c asks nothing of the element.
func (c Conditional) always() bool {
	return c.Condition.State == 0 && len(c.Condition.Is) == 0
}

// StyleParts are the declarations of s with what they ask of the element.
func (s *Style) StyleParts() []Conditional { return s.parts }

// Variables are the variables of Go its declarations name.
func (s *Style) Variables() []*Variable { return s.variables }

// Index is what build makes of the style for the cascade, made the first time it is
// asked for.
func (s *Style) Index(build func(s *Style) any) any {
	s.once.Do(func() { s.indexed = build(s) })

	return s.indexed
}

// holding are the declarations of s that hold on n.
func (s *Style) holding(n *dom.Node) []*Declaration {
	var held []*Declaration
	for _, part := range s.parts {
		if part.Condition.Holds(n) {
			held = append(held, part.Declarations...)
		}
	}

	return held
}
