package rules

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/dom"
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

// Conditional is the declarations a Style gives an element that is in State, 0 for
// whatever its states.
type Conditional struct {
	State        dom.State
	Declarations []*Declaration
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

// While is parts holding on an element in state alone, over what they ask themselves.
func While(state dom.State, parts ...Part) Conditionals {
	var held Conditionals
	for _, part := range parts {
		for _, c := range part.StyleParts() {
			c.State |= state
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

// add puts c after the parts of s, in the last one where both ask the same.
func (s *Style) add(c Conditional) {
	for _, d := range c.Declarations {
		s.variables = append(s.variables, d.Variables()...)
	}

	last := len(s.parts) - 1
	if last < 0 || s.parts[last].State != c.State {
		s.parts = append(s.parts, Conditional{
			State:        c.State,
			Declarations: slices.Clone(c.Declarations),
		})

		return
	}
	s.parts[last].Declarations = append(s.parts[last].Declarations, c.Declarations...)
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

// holding are the declarations of s that hold on an element in state.
func (s *Style) holding(state dom.State) []*Declaration {
	var held []*Declaration
	for _, part := range s.parts {
		if state.Has(part.State) {
			held = append(held, part.Declarations...)
		}
	}

	return held
}
