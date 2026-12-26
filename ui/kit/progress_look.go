package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func progressLook() []rule {
	return []rule{
		typed(selector.Any().Where(selector.Tag(barName)),
			style.Appearance(style.AppearanceAuto),
			style.BoxSizing(style.BorderBox),
		),
		typed(selector.Class("kit-progress"),
			style.Position(style.PositionRelative),
			style.Width(style.Px(200)),
			style.Height(style.Px(20)),
		),
		typed(selector.Class("kit-progress-bar"),
			style.Display(style.DisplayBlock),
			style.Width(style.Percent(100)),
			style.Height(style.Percent(100)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(4)),
			style.BackgroundColor(style.RGBA(0, 0, 0, 0.7)),
			style.AccentColor(style.Var(AccentColor)),
		),
		typed(selector.Class("kit-progress-value"),
			style.Position(style.PositionAbsolute),
			style.Top(style.Px(0)),
			style.Right(style.Px(0)),
			style.Bottom(style.Px(0)),
			style.Left(style.Px(0)),
			style.Display(style.DisplayFlex),
			style.AlignItems(style.AlignCenter),
			style.JustifyContent(style.AlignCenter),
			style.Color(style.Var(LightTextColor)),
			style.TextShadow(style.Shadow{
				X:     style.Px(1),
				Y:     style.Px(1.5),
				Color: style.RGBA(0, 0, 0, 0.8),
			}),
		),
	}
}
