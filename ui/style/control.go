package style

import "github.com/lantervale/ember/internal/computed"

// AppearanceKind is what Appearance takes: whose look a control has.
type AppearanceKind = computed.Appearance

// The looks of a control. The ones that name a control stand for AppearanceAuto,
// but for AppearanceSliderVertical.
const (
	// AppearanceNone leaves a control to its rules alone.
	AppearanceNone = computed.AppearanceNone
	// AppearanceAuto is the look the engine gives it: a control's, and that
	// of a range or a progress on an element of another tag given ui.Range
	// or ui.ShowProgress.
	AppearanceAuto           = computed.AppearanceAuto
	AppearanceButton         = computed.AppearanceButton
	AppearanceCheckbox       = computed.AppearanceCheckbox
	AppearanceListbox        = computed.AppearanceListbox
	AppearanceMenulist       = computed.AppearanceMenulist
	AppearanceMenulistButton = computed.AppearanceMenulistButton
	AppearanceMeter          = computed.AppearanceMeter
	AppearanceProgressBar    = computed.AppearanceProgressBar
	AppearanceRadio          = computed.AppearanceRadio
	AppearanceSearchfield    = computed.AppearanceSearchfield
	// AppearanceSliderVertical is AppearanceAuto, a range running upwards.
	AppearanceSliderVertical = computed.AppearanceSliderVertical
	AppearanceTextarea       = computed.AppearanceTextarea
	AppearanceTextfield      = computed.AppearanceTextfield
	// AppearanceBaseSelect is a select in the plain look its rules start from.
	AppearanceBaseSelect = computed.AppearanceBaseSelect
)

// AppearanceValue is what Appearance is given: an AppearanceKind, a keyword of the
// cascade, or a late value.
type AppearanceValue interface {
	AppearanceKind | Keyword | *Late[AppearanceKind]
}

// Appearance is whose look a control has.
//
//go:noinline
func Appearance[V AppearanceValue](value V) Declaration {
	return declare[AppearanceKind]("appearance", value)
}

// ResizeKind is what Resize takes: the ways a person may drag a box's size.
type ResizeKind = computed.Resize

// The ways to drag a size. ResizeBlock and ResizeInline follow the direction of the
// text.
const (
	ResizeNone       = computed.ResizeNone
	ResizeBoth       = computed.ResizeBoth
	ResizeHorizontal = computed.ResizeHorizontal
	ResizeVertical   = computed.ResizeVertical
	ResizeBlock      = computed.ResizeBlock
	ResizeInline     = computed.ResizeInline
)

// ResizeValue is what Resize is given: a ResizeKind, a keyword of the cascade, or a
// late value.
type ResizeValue interface {
	ResizeKind | Keyword | *Late[ResizeKind]
}

// Resize is whether a person may drag the size of an element, one whose Overflow is
// not OverflowVisible.
//
//go:noinline
func Resize[V ResizeValue](value V) Declaration {
	return declare[ResizeKind]("resize", value)
}
