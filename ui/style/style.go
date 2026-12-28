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

// Condition is what When asks of an element: a State, a Place, Attribute, or Parent.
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
	// Focused is the element the keyboard is on, however it got there: a field after a
	// click in it too.
	Focused = State(dom.Focus)
	// Checked is a check or a switch that is on, or the option of a group that is chosen.
	Checked = State(dom.Checked)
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

type attribute struct{ name, value string }

func (a attribute) condition() rules.Condition {
	asked := selectors.Attr(a.name).Equals(a.value)

	return matching(selectors.Any().Attr(asked))
}

// Attribute is an element whose attribute name has the value.
func Attribute(name, value string) Condition {
	return attribute{
		name:  name,
		value: value,
	}
}

type parent struct{ asked Condition }

func (p parent) condition() rules.Condition { return rules.OfParent(p.asked.condition()) }

// Parent is an element directly in one that is what condition asks: a cell of a selected
// row. It asks that one alone, not those further up, so a table in a selected row has
// cells of its own. Parent of a Parent asks two levels up.
//
//	var cell = style.New(
//		style.When(
//			style.Parent(style.Attribute("aria-selected", "true")),
//			style.BackgroundColor(gold),
//		),
//	)
func Parent(condition Condition) Condition { return parent{asked: condition} }

func matching(s selectors.Selector) rules.Condition {
	return rules.Condition{Is: []selectors.Selector{s}}
}

// When is parts for an element while it is what condition asks, and nothing otherwise.
// One When in another asks for both.
func When(condition Condition, parts ...Part) Part {
	return rules.While(condition.condition(), parts...)
}

// Placeholder is parts for the text an empty field shows (ui.Placeholder), in place of the
// field itself: its Color and its Opacity, which are all it takes. When goes round it:
//
//	var field = style.New(
//		style.Placeholder(
//			style.Color(grey),
//		),
//		style.When(
//			style.Focused,
//			style.Placeholder(style.Color(black)),
//		),
//	)
func Placeholder(parts ...Part) Part {
	return rules.OfPart(rules.PlaceholderPart, parts...)
}
