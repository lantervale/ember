package box

import "github.com/lantervale/ember/internal/computed"

// PositionOption is the position option an element placed by its anchors took: its own
// style, or that of one of its position-try-fallbacks.
type PositionOption struct {
	// Given is the option's style, and Placed the same with its anchor functions worked out.
	Given, Placed *computed.Computed
	// Fallback is set for an option of position-try-fallbacks.
	Fallback bool
}

// Length is the inset, size or margin the option gives a property in place of the
// element's declarations: its anchor functions as pixels, and all that a fallback says.
// False for another property, and where the declarations stand.
func (o *PositionOption) Length(property string) (computed.Length, bool) {
	of, placing := placingLengths[property]
	if !placing {
		return computed.Length{}, false
	}
	given := *of(o.Given)
	if given.Anchored() {
		return *of(o.Placed), true
	}

	return given, o.Fallback
}

// placingLengths are the lengths a position option may set, by their property.
//
//nolint:gochecknoglobals // lookup table
var placingLengths = map[string]func(st *computed.Computed) *computed.Length{
	"top":               func(st *computed.Computed) *computed.Length { return &st.Inset.Top },
	"right":             func(st *computed.Computed) *computed.Length { return &st.Inset.Right },
	"bottom":            func(st *computed.Computed) *computed.Length { return &st.Inset.Bottom },
	"left":              func(st *computed.Computed) *computed.Length { return &st.Inset.Left },
	computed.PropWidth:  func(st *computed.Computed) *computed.Length { return &st.Size.Width },
	computed.PropHeight: func(st *computed.Computed) *computed.Length { return &st.Size.Height },
	"min-width":         func(st *computed.Computed) *computed.Length { return &st.MinSize.Width },
	"min-height":        func(st *computed.Computed) *computed.Length { return &st.MinSize.Height },
	"max-width":         func(st *computed.Computed) *computed.Length { return &st.MaxSize.Width },
	"max-height":        func(st *computed.Computed) *computed.Length { return &st.MaxSize.Height },
	"margin-top":        func(st *computed.Computed) *computed.Length { return &st.Margin.Top },
	"margin-right":      func(st *computed.Computed) *computed.Length { return &st.Margin.Right },
	"margin-bottom":     func(st *computed.Computed) *computed.Length { return &st.Margin.Bottom },
	"margin-left":       func(st *computed.Computed) *computed.Length { return &st.Margin.Left },
}
