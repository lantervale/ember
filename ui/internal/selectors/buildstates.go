package selectors

import "github.com/lantervale/ember/ui/internal/dom"

// Hover asks for the element to be under the pointer, or to hold the one that
// is.
func (s Selector) Hover() Selector { return s.inState(dom.Hover) }

// Active asks for the element to be pressed, or to hold the one that is.
func (s Selector) Active() Selector { return s.inState(dom.Active) }

// Focus asks for the element to have the focus.
func (s Selector) Focus() Selector { return s.inState(dom.Focus) }

// FocusVisible asks for the element to have the focus and to show it, as one
// reached by the keyboard does.
func (s Selector) FocusVisible() Selector { return s.inState(dom.FocusVisible) }

// FocusWithin asks for the element to have the focus, or to hold the one that
// does.
func (s Selector) FocusWithin() Selector { return s.inState(dom.FocusWithin) }

// Target asks for the element to be the one a fragment names.
func (s Selector) Target() Selector { return s.inState(dom.Target) }

// Open asks for the element to be open: a details, a dialog or a select.
func (s Selector) Open() Selector { return s.inState(dom.Open) }

// Modal asks for the element to be a dialog shown modal.
func (s Selector) Modal() Selector { return s.inState(dom.Modal) }

// PopoverOpen asks for the element to be a popover shown.
func (s Selector) PopoverOpen() Selector { return s.inState(dom.PopoverOpen) }

// Enabled asks for the element to be a control that is not disabled.
func (s Selector) Enabled() Selector { return s.with(Pseudo(KindEnabled)) }

// Disabled asks for the element to be a disabled control.
func (s Selector) Disabled() Selector { return s.inState(dom.Disabled) }

// Checked asks for the element to be checked, or to be an option picked.
func (s Selector) Checked() Selector { return s.inState(dom.Checked) }

// Indeterminate asks for the element to be neither checked nor not, or to be a
// progress with no value.
func (s Selector) Indeterminate() Selector { return s.with(Pseudo(KindIndeterminate)) }

// ListBox asks for the element to be a select shown as rows of the page, one
// with multiple or a size above 1. It has no name in CSS.
func (s Selector) ListBox() Selector { return s.with(Pseudo(KindListBox)) }

// Default asks for the element to be what its form starts with: the box
// checked, the option picked or the first submit button.
func (s Selector) Default() Selector { return s.inState(dom.Default) }

// Required asks for the element to be a field that needs a value.
func (s Selector) Required() Selector { return s.with(Pseudo(KindRequired)) }

// Optional asks for the element to be a field that needs no value.
func (s Selector) Optional() Selector { return s.with(Pseudo(KindOptional)) }

// ReadOnly asks for the user not to be able to edit the element, which is most
// of them.
func (s Selector) ReadOnly() Selector { return s.with(Pseudo(KindReadOnly)) }

// ReadWrite asks for the user to be able to edit the element.
func (s Selector) ReadWrite() Selector { return s.with(Pseudo(KindReadWrite)) }

// PlaceholderShown asks for the element to be a field showing its placeholder.
func (s Selector) PlaceholderShown() Selector { return s.inState(dom.PlaceholderShown) }

// Valid asks for the element to be a field whose value its form takes, or a
// form of such fields.
func (s Selector) Valid() Selector { return s.inState(dom.Valid) }

// Invalid asks for the element to be a field whose value its form refuses, or a
// form holding one.
func (s Selector) Invalid() Selector { return s.inState(dom.Invalid) }

// UserValid is Valid once the user has changed the field.
func (s Selector) UserValid() Selector { return s.inState(dom.UserValid) }

// UserInvalid is Invalid once the user has changed the field.
func (s Selector) UserInvalid() Selector { return s.inState(dom.UserInvalid) }

// InRange asks for the element to be a number between its min and its max.
func (s Selector) InRange() Selector { return s.inState(dom.InRange) }

// OutOfRange asks for the element to be a number under its min or over its max.
func (s Selector) OutOfRange() Selector { return s.inState(dom.OutOfRange) }

func (s Selector) inState(state dom.State) Selector { return s.with(InState(state)) }
