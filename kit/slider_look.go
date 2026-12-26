package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func sliderLook() []rule {
	slider := selector.Class("kit-slider")

	return []rule{
		typed(shown(rangeName),
			style.Display(style.DisplayInlineBlock),
		),
		typed(selector.Any().Where(selector.Tag(rangeName)),
			style.Appearance(style.AppearanceAuto),
			style.BorderRadius(style.Px(2)),
		),
		typed(slider,
			style.Width(style.Px(160)),
			style.Height(style.Px(20)),
			style.Margin(style.Px(0)),
			style.BackgroundColor(style.RGBA(0, 0, 0, 0.7)),
			style.Color(style.Var(BorderColor)),
			style.AccentColor(style.Var(AccentColor)),
		),
		typed(slider.Disabled(),
			style.Color(style.Var(MutedColor)),
			style.AccentColor(style.Var(MutedColor)),
		),
		typed(slider.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(0)),
		),
		typed(slider,
			style.Cursor(style.CursorPointer),
		),
		typed(slider.Disabled(),
			style.Cursor(style.CursorDefault),
		),
	}
}
