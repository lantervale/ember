package selectors

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
)

//nolint:gochecknoglobals // lookup table
var stateNames = map[string]dom.State{
	"hover": dom.Hover, "focus": dom.Focus, "focus-visible": dom.FocusVisible, "active": dom.Active,
	"disabled": dom.Disabled, "checked": dom.Checked, "open": dom.Open, "modal": dom.Modal,
	"focus-within": dom.FocusWithin, "target": dom.Target, "empty": dom.Empty,
	"placeholder-shown": dom.PlaceholderShown, "default": dom.Default, "valid": dom.Valid, "invalid": dom.Invalid,
	"user-valid": dom.UserValid, "user-invalid": dom.UserInvalid, "in-range": dom.InRange, "out-of-range": dom.OutOfRange,
	"popover-open": dom.PopoverOpen,
}

func hasAttr(e *dom.Node, name string) bool { _, ok := e.Attr(name); return ok }

// field reports whether e holds or gives a value, what :optional is about: by
// what it does, or an input of a type that has no behaviour.
func field(e *dom.Node) bool {
	switch dom.BehaviourOf(e) {
	case dom.Press, dom.Check, dom.Range, dom.EditLine, dom.EditText, dom.Choice:
		return true
	case dom.NoBehaviour:
		return dom.TagOf(e) == dom.Input
	case dom.Labels, dom.OpensModal, dom.Offered, dom.Disclosure, dom.Discloser, dom.ShowsProgress,
		dom.ShowsPicture:
	}

	return false
}

// control reports whether e can be disabled, what :enabled is about.
func control(e *dom.Node) bool {
	return field(e) || dom.BehaviourOf(e) == dom.Offered || slices.Contains(grouping, dom.TagOf(e))
}

// grouping are the elements beside the fields and the options that can be disabled.
//
//nolint:gochecknoglobals // lookup table
var grouping = []dom.Tag{dom.Optgroup, dom.Fieldset}

// required reports whether e is :required: a field a value is asked of, with
// the required attribute.
func required(e *dom.Node) bool {
	if !hasAttr(e, "required") || !field(e) {
		return false
	}

	does := dom.BehaviourOf(e)
	if does == dom.NoBehaviour {
		return !slices.Contains(unrequired, inputType(e))
	}

	return does != dom.Press && does != dom.Range
}

// unrequired are the types of input without a behaviour that required does not
// apply to.
//
//nolint:gochecknoglobals // lookup table
var unrequired = []string{"hidden", "color", "image"}

func inputType(e *dom.Node) string {
	kind, _ := e.Attr("type")

	return ASCIILower(kind)
}

// editable reports whether the user can edit e, what :read-write
// matches: a text field neither read-only nor disabled, or an element, no
// input, that a contenteditable on it or above it makes editable.
func editable(e *dom.Node) bool {
	if dom.BehaviourOf(e).EditsText() {
		return usable(e)
	}
	if dom.TagOf(e) == dom.Input {
		typed := dom.BehaviourOf(e) == dom.NoBehaviour && slices.Contains(dates, inputType(e))
		return typed && usable(e)
	}
	for p := e; p != nil; p = dom.ParentOf(p) {
		if v, ok := p.Attr("contenteditable"); ok {
			switch ASCIILower(v) {
			case "", "true", "plaintext-only":
				return true
			case "false":
				return false
			}
		}
	}
	return false
}

// usable reports whether a field is neither read-only nor disabled.
func usable(e *dom.Node) bool {
	_, ro := e.Attr("readonly")
	_, off := e.Attr("disabled")
	return !ro && !off && !dom.StateOf(e).Has(dom.Disabled)
}

// dates are the types of input without a behaviour a value is typed in.
//
//nolint:gochecknoglobals // lookup table
var dates = []string{"date", "datetime-local", "month", "time", "week"}

// StateNamed is the state the pseudo-class name asks for, and whether one is
// named so.
func StateNamed(name string) (dom.State, bool) {
	state, ok := stateNames[name]

	return state, ok
}
