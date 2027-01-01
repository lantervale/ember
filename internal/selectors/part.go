package selectors

import "strings"

// PartState is the states of a scrollbar's part that its pseudo-classes
// ask for (::-webkit-scrollbar-thumb:vertical): a selector holds where
// the part is in each.
type PartState uint16

const (
	PartVertical PartState = 1 << iota
	PartHorizontal
	PartStart
	PartEnd
	PartCornerPresent
	PartEnabled
	PartNoButton
	// A hovered and a pressed part, a bar's or a control's, from under
	// the pointer.
	PartHover
	PartActive
	PartDecrement
	PartIncrement
	// The states no part of ui's bars is ever in: the buttons Chrome on
	// macOS never places itself, and a bar that can't scroll.
	PartSingleButton
	PartDoubleButton
	PartDisabled
	// PartWindowInactive is read as the selector's :window-inactive.
	PartWindowInactive
)

//nolint:gochecknoglobals // lookup table
var partStates = map[string]PartState{
	"vertical": PartVertical, "horizontal": PartHorizontal, "start": PartStart, "end": PartEnd,
	"corner-present": PartCornerPresent, "enabled": PartEnabled, "no-button": PartNoButton, "hover": PartHover,
	"active": PartActive, "decrement": PartDecrement, "increment": PartIncrement, "single-button": PartSingleButton,
	"double-button": PartDoubleButton, "disabled": PartDisabled, "window-inactive": PartWindowInactive,
}

// String is the pseudo-classes asking for s, in the order of PartState.
func (s PartState) String() string {
	var b strings.Builder
	for st := PartVertical; st <= PartWindowInactive; st <<= 1 {
		if s&st == 0 {
			continue
		}
		for name, v := range partStates {
			if v == st {
				b.WriteString(":" + name)
			}
		}
	}
	return b.String()
}

// PartStateNamed is the state of a scrollbar's part the pseudo-class name asks
// for, and whether one is named so.
func PartStateNamed(name string) (PartState, bool) {
	state, ok := partStates[name]

	return state, ok
}

// BeforeMarker and AfterMarker name the ::marker of a ::before or an
// ::after that is a list item, as a selector's PseudoElement.
const (
	BeforeMarker = "before::marker"
	AfterMarker  = "after::marker"
)

// NativeClass is the user agent's pseudo-class of the rules that draw a
// control's own look, which hold while its appearance isn't none: Export
// writes it as an attribute only the controls of appearance: none lack.
const NativeClass = "-ember-native"

// PlainClass is the user agent's pseudo-class of the rules that draw the frame of a
// control, which hold while it draws its own look and the page sets neither its border
// nor its background.
const PlainClass = "-ember-plain"

// ListBoxClass is the user agent's pseudo-class of a select shown as a
// listbox, Chrome's :-internal-list-box.
const ListBoxClass = "-ember-listbox"

// BaseSelectClass is the user agent's pseudo-class of the rules of a
// select of appearance base-select, which hold only while it is one.
const BaseSelectClass = "-ember-base-select"
