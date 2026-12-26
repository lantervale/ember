package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func popUpLook() []rule {
	popUp := selector.Tag("select").Class("kit-pop-up")

	return []rule{
		typed(popUp,
			style.PaddingTop(style.Px(4)),
			style.PaddingRight(style.Px(26)),
			style.PaddingBottom(style.Px(4)),
			style.PaddingLeft(style.Px(10)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(4)),
			style.BackgroundColor(style.Var(ButtonColor)),
			style.BackgroundImage(style.Picture("images/chevron.png")),
			style.BackgroundPosition(style.FromEnd(style.Px(9)), style.Centered),
			style.Color(style.Var(LightTextColor)),
			style.AccentColor(style.Var(HoverColor)),
			style.FontSize(style.Px(13)),
			style.TextShadow(style.Shadow{
				X:     style.Px(1),
				Y:     style.Px(1.5),
				Color: style.RGBA(0, 0, 0, 0.8),
			}),
		),
		typed(popUp.Hover(),
			style.BackgroundColor(style.Var(HoverColor)),
			style.BackgroundImage(style.Picture("images/chevron-accent.png")),
			style.Color(style.Var(AccentColor)),
		),
		typed(popUp.Active(),
			style.BackgroundColor(style.Var(ActiveColor)),
			style.BackgroundImage(style.Picture("images/chevron-accent.png")),
			style.Color(style.Var(AccentColor)),
		),
		typed(popUp.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(0)),
		),
		typed(popUp,
			style.Cursor(style.CursorPointer),
		),
		typed(popUp.Disabled(),
			style.Cursor(style.CursorDefault),
		),
	}
}
