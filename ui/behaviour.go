package ui

import "github.com/lantervale/ember/ui/internal/dom"

// Behaviour is what an element does, read back with Node.Behaviour: given
// by an argument such as Press, or asked for by its tag, as a button's
// (decision 0300). An element has one at most, the last given.
type Behaviour = dom.Behaviour

// Press has an element of any tag do what a button does: it takes the
// focus, in the Tab order and by a click, and a click, Enter, Space, a
// pad's South or automation's press is a Clicked. It reads a button's
// attributes: Disabled, Value, a Type of "submit" or "reset",
// popovertarget and formmethod. It gives the element no look, and without
// a type it submits no form.
func Press() Arg { return behaviour(dom.Press) }

func behaviour(b Behaviour) Arg {
	return option(func(n *Node) { n.SetBehaviour(b) })
}

// presses reports whether n does what a button does.
func presses(n *Node) bool { return n.Behaviour() == dom.Press }
