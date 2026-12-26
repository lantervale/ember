package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func sliderLook() []rule {
	slider := selector.Class("kit-slider").Attr(selector.Attr("type").Equals("range"))

	return []rule{
		typed(slider,
			style.Width(style.Px(160)),
			style.Height(style.Px(20)),
			style.Margin(style.Px(0)),
			style.BackgroundColor(style.RGBA(0, 0, 0, 0.7)),
			style.Color(style.Var(borderColor)),
			style.AccentColor(style.Var(accentColor)),
		),
		typed(slider.Disabled(),
			style.Color(style.Var(mutedColor)),
			style.AccentColor(style.Var(mutedColor)),
		),
		typed(slider.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(accentColor)),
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
