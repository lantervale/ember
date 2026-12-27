package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// menuLook draws a dark box, items hovered in the hover colour with the accent text.
func menuLook() []rule {
	menu := selector.Class("kit-menu")
	item := selector.Class("kit-menu-item")

	return []rule{
		typed(menu,
			style.Position(style.PositionAbsolute),
			style.Top(style.Percent(100)),
			style.Left(style.Px(0)),
			style.ZIndex(200),
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
			style.MinWidth(style.Px(150)),
			style.Padding(style.Px(4)),
			style.BackgroundColor(style.Var(WindowBarColor)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(4)),
			style.Color(style.Var(LightTextColor)),
			style.FontSize(style.Var(FontSize)),
			style.FontWeight(style.WeightNormal),
			style.TextAlign(style.TextAlignLeft),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
		// Author rules outrank the user-agent's: a closed menu is hidden here too.
		typed(menu.Not(selector.Any().Attr(selector.Attr("open"))),
			style.Display(style.DisplayNone),
		),
		typed(item,
			style.Position(style.PositionRelative),
			style.Display(style.DisplayFlex),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(24)),
			style.PaddingXY(style.Px(8), style.Px(2)),
			style.Border(style.Px(1), style.BorderSolid, style.Transparent),
			style.BorderRadius(style.Px(3)),
			style.Color(style.Var(LightTextColor)),
			style.Cursor(style.CursorDefault),
		),
		typed(item.Child(selector.Class("kit-menu-label")),
			style.Flex(1, 1, style.Percent(0)),
		),
		typed(item.Attr(selector.Attr("aria-checked").Equals("false")).Child(selector.Class("kit-menu-check")),
			style.Visibility(style.VisibilityHidden),
		),
		typed(menu.Class("kit-checks").Child(item.Not(selector.Any().Attr(selector.Attr("aria-checked")))),
			style.PaddingLeft(style.Px(46)),
		),
		typed(item.Child(selector.Class("kit-shortcut")),
			style.Color(style.Var(MutedColor)),
		).also(item.Child(selector.Class("kit-submenu-arrow"))),
		typed(item.Hover(),
			style.BackgroundColor(style.Var(HoverColor)),
			style.BorderColor(style.Var(BorderColor)),
			style.Color(style.Var(AccentColor)),
		).also(item.Attr(selector.Attr("aria-expanded").Equals("true"))),
		typed(item.FocusVisible(),
			style.Outline(style.Px(1), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-1)),
		),
		typed(item.Attr(selector.Attr("aria-disabled").Equals("true")),
			style.Color(style.Var(MutedColor)),
			style.BackgroundColor(style.Transparent),
			style.BorderColor(style.Transparent),
		),
		typed(menu.Descendant(menu),
			style.Top(style.Px(-5)),
			style.Left(style.Percent(100)),
		),
		typed(menu.Child(selector.Class("kit-separator")),
			style.MarginXY(style.Px(2), style.Px(4)),
		),
		typed(selector.Class("kit-menu-button"),
			style.Position(style.PositionRelative),
		),
	}
}
