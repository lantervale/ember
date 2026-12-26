package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func buttonLook() []rule {
	button := selector.Class("kit-button")
	primary := button.Class("kit-primary")
	destructive := button.Class("kit-destructive")

	return []rule{
		typed(button,
			style.PaddingXY(style.Px(10), style.Px(4)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(4)),
			style.BackgroundColor(style.Var(ButtonColor)),
			style.Color(style.Var(LightTextColor)),
			style.TextShadow(style.Shadow{
				X:     style.Px(1),
				Y:     style.Px(1.5),
				Color: style.RGBA(0, 0, 0, 0.8),
			}),
		),
		typed(button.Hover(),
			style.BackgroundColor(style.Var(HoverColor)),
			style.Color(style.Var(AccentColor)),
		),
		typed(button.Active(),
			style.BackgroundColor(style.Var(ActiveColor)),
			style.Color(style.Var(AccentColor)),
		),
		typed(button.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(0)),
		),

		typed(primary,
			style.BackgroundColor(style.Hex("#e0a040")),
			style.Color(style.Hex("#2a1a08")),
			style.TextShadow(style.NoShadow),
		),
		typed(primary.Hover(),
			style.BackgroundColor(style.Hex("#eab25a")),
		),
		typed(primary.Active(),
			style.BackgroundColor(style.Hex("#c88a2c")),
		),

		typed(destructive,
			style.BackgroundColor(style.Hex("#c8473d")),
			style.Color(style.Hex("#fff2ee")),
			style.TextShadow(style.NoShadow),
		),
		typed(destructive.Hover(),
			style.BackgroundColor(style.Hex("#d65a4f")),
			style.Color(style.Hex("#fff")),
		),
		typed(destructive.Active(),
			style.BackgroundColor(style.Hex("#a83a31")),
			style.Color(style.Hex("#fff")),
		),

		typed(button.Disabled(),
			style.BackgroundColor(style.Var(DisabledColor)),
			style.Color(style.Var(MutedColor)),
		),
		typed(button,
			style.Cursor(style.CursorPointer),
		),
		typed(button.Disabled(),
			style.Cursor(style.CursorDefault),
		),
	}
}
