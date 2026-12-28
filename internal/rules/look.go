package rules

// Look is the look of its control a rule holds in, by the element's computed
// appearance.
type Look uint8

const (
	// AnyLook is a rule that holds whatever the look.
	AnyLook Look = iota
	// NativeLook is a control drawing its own look: its appearance is not none.
	NativeLook
	// PlainLook is a control drawing its own look whose border and background no style
	// of the page sets: Chrome draws a field and a button without it once one does.
	PlainLook
	// BaseSelectLook is a select of appearance base-select.
	BaseSelectLook
)
