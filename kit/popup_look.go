package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // made once, shared by every pop-up
var popUpStyle = style.New(
	style.TextIndent(style.Px(0)),
	style.AlignContent(style.AlignCenter),
	style.WhiteSpace(style.WhiteSpaceNoWrap),
	style.PaddingTop(style.Px(4)),
	style.PaddingRight(style.Px(26)),
	style.PaddingBottom(style.Px(4)),
	style.PaddingLeft(style.Px(10)),
	style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
	style.BorderRadius(style.Px(4)),
	style.BackgroundColor(style.Var(ButtonColor)),
	style.BackgroundRepeat(style.NoRepeat),
	style.BackgroundPosition(style.FromEnd(style.Px(9)), style.Centered),
	style.Color(style.Var(LightTextColor)),
	style.AccentColor(style.Var(HoverColor)),
	style.FontSize(style.Px(13)),
	style.TextShadow(style.VarInto(ButtonTextShadowColor, textShadow)),
	style.Cursor(style.CursorPointer),

	style.When(
		style.Hovered,
		style.BackgroundColor(style.Var(HoverColor)),
		style.Color(style.Var(AccentColor)),
	),
	style.When(
		style.Pressed,
		style.BackgroundColor(style.Var(ActiveColor)),
		style.Color(style.Var(AccentColor)),
	),
	style.When(
		style.FocusShown,
		style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
		style.OutlineOffset(style.Px(0)),
	),
	style.When(
		style.Disabled,
		style.Cursor(style.CursorDefault),
	),
)

// popUpLook is a pop-up's chevron, a picture of the theme's own files.
func popUpLook() []rule {
	popUp := selector.Class("kit-pop-up")
	either := selector.Any()

	return []rule{
		typed(either.Where(popUp),
			style.BackgroundImage(style.Picture("images/chevron.png")),
		),
		typed(either.Where(popUp.Hover()),
			style.BackgroundImage(style.Picture("images/chevron-accent.png")),
		).also(
			either.Where(popUp.Active()),
		),
	}
}
