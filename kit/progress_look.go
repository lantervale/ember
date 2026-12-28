package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// The style of a progress bar: a box, the bar that fills it, and the percentage over it.
//
//nolint:gochecknoglobals // made once, shared by every progress bar
var (
	progressStyle = style.New(
		style.Position(style.PositionRelative),
		style.Width(style.Px(200)),
		style.Height(style.Px(20)),
	)

	progressBarStyle = style.New(
		style.Appearance(style.AppearanceAuto),
		style.BoxSizing(style.BorderBox),
		style.Display(style.DisplayBlock),
		style.Width(style.Percent(100)),
		style.Height(style.Percent(100)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
		style.BorderRadius(style.Px(4)),
		style.BackgroundColor(style.Var(TrackColor)),
		style.AccentColor(style.Var(AccentColor)),
	)

	progressValueStyle = style.New(
		style.Position(style.PositionAbsolute),
		style.Inset(style.Px(0)),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
		style.Color(style.Var(LightTextColor)),
		style.TextShadow(style.VarInto(ButtonTextShadowColor, textShadow)),
	)
)
