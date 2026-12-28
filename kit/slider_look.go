package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// sliderStyle is that of a slider: its background is the track, its accent colour the fill
// and the thumb.
//
//nolint:gochecknoglobals // made once, shared by every slider
var sliderStyle = style.New(
	style.Appearance(style.AppearanceAuto),
	style.BorderRadius(style.Px(2)),
	style.Width(style.Px(160)),
	style.Height(style.Px(20)),
	style.Margin(style.Px(0)),
	style.BackgroundColor(style.Var(TrackColor)),
	style.Color(style.Var(BorderColor)),
	style.AccentColor(style.Var(AccentColor)),
	style.Cursor(style.CursorPointer),

	style.When(
		style.FocusShown,
		style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
		style.OutlineOffset(style.Px(0)),
	),
	style.When(
		style.Disabled,
		style.Color(style.Var(MutedColor)),
		style.AccentColor(style.Var(MutedColor)),
		style.Cursor(style.CursorDefault),
	),
)

// sliderLook lays a slider in its line, as a style cannot ask whether an element is hidden.
func sliderLook() []rule {
	return []rule{
		typed(shown(rangeName),
			style.Display(style.DisplayInlineBlock),
		),
	}
}
