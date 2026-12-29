package rules

import (
	"fmt"
	"slices"
	"strings"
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

// PlaceholderPart is the text an empty field shows, as Conditional.Of names it.
const PlaceholderPart = "placeholder"

// Conditional is the declarations a Style gives an element that is all its Condition asks.
type Conditional struct {
	// Of is the part of the element they are for, named as its pseudo-element is; "" for
	// the element itself.
	Of           string
	Condition    Condition
	Declarations []*Declaration
}

// Condition is what an element is asked for: to be in State, to match each selector of Is,
// which reads nothing but the element and its place among its siblings, and to have a
// parent that is what each of Parents asks. A change of the first two has the element
// styled again without a rule to ask for it; the cascade follows the third. The zero value
// holds on every element.
type Condition struct {
	State   dom.State
	Is      []selectors.Selector
	Parents []*ParentCondition
}

// ParentCondition is a Condition asked of the parent of an element.
type ParentCondition struct {
	Condition

	// text tells apart what two of them ask.
	text string
}

// OfParent is c asked of an element's parent. An element without one is not what it asks.
func OfParent(c Condition) Condition {
	asked := &ParentCondition{
		Condition: c,
		text:      c.text(),
	}

	return Condition{Parents: []*ParentCondition{asked}}
}

// Same reports whether p and other ask the same.
func (p *ParentCondition) Same(other *ParentCondition) bool {
	return p == other || p.text == other.text
}

func (c Condition) text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d", c.State)
	for _, s := range c.Is {
		fmt.Fprintf(&b, " is(%s)", s)
	}
	for _, p := range c.Parents {
		fmt.Fprintf(&b, " in(%s)", p.text)
	}

	return b.String()
}

// Holds reports whether n is what c asks.
func (c Condition) Holds(n *dom.Node) bool {
	if !c.HoldsAlone(n) {
		return false
	}
	for _, p := range c.Parents {
		parent := dom.ParentOf(n)
		if parent == nil || !p.Holds(parent) {
			return false
		}
	}

	return true
}

// HoldsAlone reports whether n is what c asks of the element itself, whatever its parent.
func (c Condition) HoldsAlone(n *dom.Node) bool {
	if !dom.StateOf(n).Has(c.State) {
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
		State:   c.State | other.State,
		Is:      slices.Concat(c.Is, other.Is),
		Parents: slices.Concat(c.Parents, other.Parents),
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

// OfPart is parts for the part of an element that name says, over any they name.
func OfPart(name string, parts ...Part) Conditionals {
	var held Conditionals
	for _, part := range parts {
		for _, c := range part.StyleParts() {
			c.Of = name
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
	if last >= 0 && s.parts[last].Of == c.Of && s.parts[last].always() && c.always() {
		s.parts[last].Declarations = append(s.parts[last].Declarations, c.Declarations...)

		return
	}
	s.parts = append(s.parts, Conditional{
		Of:           c.Of,
		Condition:    c.Condition,
		Declarations: slices.Clone(c.Declarations),
	})
}

// always reports whether c asks nothing of the element.
func (c Conditional) always() bool {
	asked := c.Condition

	return asked.State == 0 && len(asked.Is) == 0 && len(asked.Parents) == 0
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

// holding are the declarations of s that hold on n itself, those of its parts left out.
func (s *Style) holding(n *dom.Node) []*Declaration {
	var held []*Declaration
	for _, part := range s.parts {
		if part.Of == "" && part.Condition.Holds(n) {
			held = append(held, part.Declarations...)
		}
	}

	return held
}
