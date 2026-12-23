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

// Check has an element of any tag do what a checkbox does: it takes the
// focus, and a click, Space, a pad's South or automation's press or set
// checks or unchecks it, an Edited and a Changed each time. It reads a
// checkbox's attributes: Checked, Disabled and required. Document.Checked
// and SetChecked read and set it, and :checked styles it: it gives the
// element no look, a switch being a check that looks like one.
func Check() Arg { return behaviour(dom.Check) }

func behaviour(b Behaviour) Arg {
	return option(func(n *Node) { n.SetBehaviour(b) })
}

// presses reports whether n does what a button does.
func presses(n *Node) bool { return n.Behaviour() == dom.Press }

// checks reports whether n does what a checkbox does.
func checks(n *Node) bool { return n.Behaviour() == dom.Check }

// operated reports whether what n does is worked by the user: it takes the
// focus, a label works it, and a disabled fieldset disables it.
func operated(n *Node) bool { return presses(n) || checks(n) }
