package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// The button's own style, and its variants, which only give its colours other values.
//
//nolint:gochecknoglobals // made once, shared by every button
var (
	buttonStyle = style.New(
		style.PaddingXY(style.Px(10), style.Px(4)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
		style.BorderRadius(style.Px(4)),
		style.BackgroundColor(style.Var(ButtonColor)),
		style.Color(style.Var(ButtonTextColor)),
		style.TextShadow(style.VarInto(ButtonTextShadowColor, textShadow)),
		style.Cursor(style.CursorPointer),

		style.When(
			style.Hovered,
			style.BackgroundColor(style.Var(ButtonHoverColor)),
			style.Color(style.Var(ButtonHoverTextColor)),
		),
		style.When(
			style.Pressed,
			style.BackgroundColor(style.Var(ButtonActiveColor)),
			style.Color(style.Var(ButtonActiveTextColor)),
		),
		style.When(
			style.FocusShown,
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(0)),
		),
		style.When(
			style.Disabled,
			style.BackgroundColor(style.Var(DisabledColor)),
			style.Color(style.Var(MutedColor)),
			style.Cursor(style.CursorDefault),
		),
	)

	primaryStyle = style.New(
		style.Set(ButtonColor, style.Hex("#e0a040")),
		style.Set(ButtonHoverColor, style.Hex("#eab25a")),
		style.Set(ButtonActiveColor, style.Hex("#c88a2c")),
		style.Set(ButtonTextColor, style.Hex("#2a1a08")),
		style.Set(ButtonHoverTextColor, style.Hex("#2a1a08")),
		style.Set(ButtonActiveTextColor, style.Hex("#2a1a08")),
		style.Set(ButtonTextShadowColor, style.RGBA(0, 0, 0, 0)),
	)

	destructiveStyle = style.New(
		style.Set(ButtonColor, style.Hex("#c8473d")),
		style.Set(ButtonHoverColor, style.Hex("#d65a4f")),
		style.Set(ButtonActiveColor, style.Hex("#a83a31")),
		style.Set(ButtonTextColor, style.Hex("#fff2ee")),
		style.Set(ButtonHoverTextColor, style.Hex("#fff")),
		style.Set(ButtonActiveTextColor, style.Hex("#fff")),
		style.Set(ButtonTextShadowColor, style.RGBA(0, 0, 0, 0)),
	)

	// menuButtonStyle has a button's menu open against it.
	menuButtonStyle = style.New(
		style.Position(style.PositionRelative),
	)
)

// textShadow is the shadow under a button's text, in colour.
func textShadow(colour style.AnyColor) []style.Shadow {
	under := style.Shadow{
		X:     style.Px(1),
		Y:     style.Px(1.5),
		Color: colour,
	}

	return []style.Shadow{under}
}
