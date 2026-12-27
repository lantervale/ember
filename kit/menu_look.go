package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// What a menu gives its items, and an item its parts and the menu it opens.
//
//nolint:gochecknoglobals // as the palette
var (
	menuTop  = style.Custom("menu-top", style.Percent(100))
	menuLeft = style.Custom("menu-left", style.Px(0))

	// menuItemStart is the room before an item's text.
	menuItemStart = style.Custom("menu-item-start", style.Px(8))

	// menuCheckCut is how much of an item's check is cut from each side: all of it, or
	// less than nothing, for its shadow.
	menuCheckCut = style.Custom("menu-check-cut", style.Px(-4))
)

// The menu's own style and its parts': a dark box, items hovered in the hover colour with
// the accent text.
//
//nolint:gochecknoglobals // made once, shared by every menu
var (
	menuStyle = style.New(
		style.Position(style.PositionAbsolute),
		style.Top(style.Var(menuTop)),
		style.Left(style.Var(menuLeft)),
		style.ZIndex(200),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.MinWidth(style.Px(150)),
		style.Padding(style.Px(4)),
		style.BackgroundColor(style.Var(MenuColor)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
		style.BorderRadius(style.Px(4)),
		style.Color(style.Var(LightTextColor)),
		style.FontSize(style.Var(FontSize)),
		style.FontWeight(style.WeightNormal),
		style.TextAlign(style.TextAlignLeft),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.Set(menuItemStart, style.Px(8)),
	)

	// menuOfChecksStyle lines the text of the plain items up with that of the checked ones.
	menuOfChecksStyle = style.New(
		style.Set(menuItemStart, style.Px(46)),
	)

	menuItemLit = style.New(
		style.BackgroundColor(style.Var(MenuItemHoverColor)),
		style.BorderColor(style.Var(BorderColor)),
		style.Color(style.Var(MenuItemHoverTextColor)),
	)

	menuItemStyle = style.New(
		style.Position(style.PositionRelative),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.Gap(style.Px(24)),
		style.PaddingXY(style.Px(8), style.Px(2)),
		style.PaddingLeft(style.Var(menuItemStart)),
		style.Border(style.Px(1), style.BorderSolid, style.Transparent),
		style.BorderRadius(style.Px(3)),
		style.Color(style.Var(LightTextColor)),
		style.Cursor(style.CursorDefault),

		// a menu it opens stands beside it
		style.Set(menuTop, style.Px(-5)),
		style.Set(menuLeft, style.Percent(100)),

		style.When(
			style.Hovered,
			menuItemLit,
		),
		style.When(
			style.Attribute("aria-expanded", "true"),
			menuItemLit,
		),
		style.When(
			style.FocusShown,
			style.Outline(style.Px(1), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-1)),
		),
		style.When(
			style.Attribute("aria-disabled", "true"),
			style.Color(style.Var(MutedColor)),
			style.BackgroundColor(style.Transparent),
			style.BorderColor(style.Transparent),
		),
	)

	// checkItemStyle is what an item with a check has besides.
	checkItemStyle = style.New(
		style.PaddingLeft(style.Px(8)),
		style.Set(menuCheckCut, style.Px(-4)),

		style.When(
			style.Attribute("aria-checked", "false"),
			style.Set(menuCheckCut, style.Percent(50)),
		),
	)

	menuCheckStyle = style.New(
		style.Flex(0, 0, style.Auto),
		style.Width(style.Px(14)),
		style.ClipPath(style.VarInto(menuCheckCut, cutAllRound)),
	)

	menuLabelStyle = style.New(
		style.Flex(1, 1, style.Percent(0)),
	)

	// menuAsideStyle is a shortcut's, and the arrow's of a submenu.
	menuAsideStyle = style.New(
		style.Color(style.Var(MutedColor)),
	)
)

func cutAllRound(cut style.Size) style.ClipShape {
	return style.InsetShape(cut, cut, cut, cut)
}

// menuLook is what the menu's own style does not say. A closed menu is hidden by a rule, so
// that no display of a program's class opens it.
func menuLook() []rule {
	menu := selector.Class("kit-menu")

	return []rule{
		typed(menu.Not(selector.Any().Attr(selector.Attr("open"))),
			style.Display(style.DisplayNone),
		),
		typed(menu.Child(selector.Class("kit-separator")),
			style.MarginXY(style.Px(2), style.Px(4)),
		),
	}
}
