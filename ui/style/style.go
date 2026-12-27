package style

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// Style is settings that many elements take as one, with what changes while they are
// hovered, pressed and so on (When). Make it once, in a variable of your package, and give
// it to as many elements as you want (ui.Styled): they share it, and it costs each of them
// next to nothing.
type Style = rules.Style

// Part is what New takes: a Setting, what holds When, or another Style, which this one
// builds on.
type Part = rules.Part

// Given is what ui.Styled takes: a Setting, or a Style.
type Given = rules.Given

// New is the style of parts, in their order: of two settings of one property that both
// hold, the later wins. So write first what always holds, then the states.
//
//	var button = style.New(
//		style.BackgroundColor(blue),
//
//		style.When(
//			style.Hovered,
//			style.BackgroundColor(gold),
//		),
//	)
func New(parts ...Part) *Style { return rules.NewStyle(parts...) }

// Condition is what When asks of an element: a State, a Place, Class or
// Attribute.
type Condition interface {
	condition() rules.Condition
}

// State is something an element is or not while the player uses it.
type State dom.State

const (
	// Hovered is an element under the pointer, and all those that hold it.
	Hovered = State(dom.Hover)
	// Pressed is an element the pointer is pressed on, and all those that hold it.
	Pressed = State(dom.Active)
	// FocusShown is the element the keyboard is on, where that shows: after Tab or an
	// arrow, not after a click on a button.
	FocusShown = State(dom.FocusVisible)
	// Disabled is a control that takes no input.
	Disabled = State(dom.Disabled)
)

func (s State) condition() rules.Condition { return rules.Condition{State: dom.State(s)} }

// Place is where an element stands among those of its parent, text left out. It follows
// the elements added and removed.
type Place uint8

const (
	// First is the first of them.
	First Place = iota
	// Last is the last of them.
	Last
	// Even is every second one: the second, the fourth and so on.
	Even
)

func (p Place) condition() rules.Condition {
	switch p {
	case First:
		return matching(selectors.Any().FirstChild())
	case Last:
		return matching(selectors.Any().LastChild())
	case Even:
		return matching(selectors.Any().NthChild(2, 0))
	}

	return rules.Condition{}
}

type written struct{ is selectors.Selector }

func (w written) condition() rules.Condition { return matching(w.is) }

// Class is an element that has the class name.
func Class(name string) Condition { return written{is: selectors.Class(name)} }

// Attribute is an element whose attribute name has the value.
func Attribute(name, value string) Condition {
	asked := selectors.Attr(name).Equals(value)

	return written{is: selectors.Any().Attr(asked)}
}

// NoAttribute is an element without the attribute name.
func NoAttribute(name string) Condition {
	having := selectors.Any().Attr(selectors.Attr(name))

	return written{is: selectors.Any().Not(having)}
}

func matching(s selectors.Selector) rules.Condition {
	return rules.Condition{Is: []selectors.Selector{s}}
}

// When is parts for an element while it is what condition asks, and nothing otherwise.
// One When in another asks for both.
func When(condition Condition, parts ...Part) Part {
	return rules.While(condition.condition(), parts...)
}
