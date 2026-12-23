package selectors

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/dom"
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

// fields are the elements :optional is about.
//
//nolint:gochecknoglobals // lookup table
var fields = []dom.Tag{dom.Button, dom.Input, dom.Select, dom.Textarea}

// required reports whether e is :required: a select, a textarea, or an
// input of a type a value is asked of, with the required attribute.
func required(e *dom.Node) bool {
	if !hasAttr(e, "required") {
		return false
	}
	if e.Tag() == dom.Input {
		kind, _ := e.Attr("type")
		return !slices.Contains(unrequired, ASCIILower(kind))
	}
	return e.Tag() == dom.Select || e.Tag() == dom.Textarea
}

// unrequired are the types of input required does not apply to.
//
//nolint:gochecknoglobals // lookup table
var unrequired = strings.Fields("hidden range color submit image reset button")

// editable reports whether the user can edit e, what :read-write
// matches: a text field neither read-only nor disabled, or an element a
// contenteditable on it or above it makes editable.
func editable(e *dom.Node) bool {
	if e.Tag() == dom.Input {
		kind, _ := e.Attr("type")
		return !slices.Contains(uneditable, ASCIILower(kind)) && usable(e)
	}
	if e.Tag() == dom.Textarea {
		return usable(e)
	}
	for p := e; p != nil; p = p.Parent() {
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
	return !ro && !off && !e.State().Has(dom.Disabled)
}

// uneditable are the types of input no text is typed in.
//
//nolint:gochecknoglobals // lookup table
var uneditable = []string{"checkbox", "radio", "range", "color", "file", "hidden", "submit", "reset", "button", "image"}

// controls are the elements :enabled is about.
//
//nolint:gochecknoglobals // lookup table
var controls = []dom.Tag{dom.Button, dom.Input, dom.Select, dom.Textarea, dom.Option, dom.Optgroup, dom.Fieldset}

// StateNamed is the state the pseudo-class name asks for, and whether one is
// named so.
func StateNamed(name string) (dom.State, bool) {
	state, ok := stateNames[name]

	return state, ok
}
