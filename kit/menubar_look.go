package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// The style of a menu bar and of its titles: on the dark button colour, the open one
// hovered.
//
//nolint:gochecknoglobals // made once, shared by every bar
var (
	menuBarStyle = style.New(
		style.PaddingXY(style.Px(4), style.Px(2)),
		style.BackgroundColor(style.Var(ButtonColor)),
		style.Color(style.Var(LightTextColor)),
	)

	menuBarItemLit = style.New(
		style.BackgroundColor(style.Var(HoverColor)),
		style.Color(style.Var(AccentColor)),
	)

	menuBarItemStyle = style.New(
		style.Position(style.PositionRelative),
		style.PaddingXY(style.Px(8), style.Px(2)),
		style.BorderRadius(style.Px(3)),
		style.Cursor(style.CursorDefault),

		style.When(
			style.Hovered,
			menuBarItemLit,
		),
		style.When(
			style.Attribute("aria-expanded", "true"),
			menuBarItemLit,
		),
		style.When(
			style.FocusShown,
			style.Outline(style.Px(1), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-1)),
		),
	)
)

// menuBarLook lays a bar's titles in a row, as a style cannot ask whether an element is
// hidden.
func menuBarLook() []rule {
	return []rule{
		typed(shownOf("kit-menu-bar"),
			style.Display(style.DisplayFlex),
		),
	}
}
