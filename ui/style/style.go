package style

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// Style is settings that many elements take as one, with what they are in each of their
// states. Make it once, in a variable of your package, and give it to as many elements as
// you want (ui.Styled): they share it, and it costs each of them next to nothing.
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

// State is something an element is or not while the player uses it.
type State = dom.State

const (
	// Hovered is an element under the pointer, and all those that hold it.
	Hovered State = dom.Hover
	// Pressed is an element the pointer is pressed on, and all those that hold it.
	Pressed State = dom.Active
	// FocusShown is the element the keyboard is on, where that shows: after Tab or an
	// arrow, not after a click on a button.
	FocusShown State = dom.FocusVisible
	// Disabled is a control that takes no input.
	Disabled State = dom.Disabled
)

// When is parts for an element while it is in state, and nothing otherwise. One When in
// another asks for both states.
func When(state State, parts ...Part) Part { return rules.While(state, parts...) }
