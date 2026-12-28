package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// withChecks is the attribute of a menu that holds an item with a check: its plain items
// line their text up past the checks.
const withChecks = "data-with-checks"

// The menu's own style and its parts': a dark box, items hovered in the hover colour with
// the accent text.
//
//nolint:gochecknoglobals // made once, shared by every menu
var (
	menuStyle = style.New(
		style.Position(style.PositionAbsolute),
		style.Top(style.Percent(100)),
		style.Left(style.Px(0)),
		style.ZIndex(200),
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
	)

	// subMenuStyle is that of a menu beside the item that opens it.
	subMenuStyle = style.New(
		menuStyle,
		style.Top(style.Px(-5)),
		style.Left(style.Percent(100)),
	)

	menuItemLit = style.New(
		style.BackgroundColor(style.Var(MenuItemHoverColor)),
		style.BorderColor(style.Var(BorderColor)),
		style.Color(style.Var(MenuItemHoverTextColor)),
	)

	// checkItemStyle is that of an item with a check, and what a plain one builds on.
	checkItemStyle = style.New(
		style.Position(style.PositionRelative),
		style.AlignItems(style.AlignCenter),
		style.Gap(style.Px(24)),
		style.PaddingXY(style.Px(8), style.Px(2)),
		style.Border(style.Px(1), style.BorderSolid, style.Transparent),
		style.BorderRadius(style.Px(3)),
		style.Color(style.Var(LightTextColor)),
		style.Cursor(style.CursorDefault),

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

	menuItemStyle = style.New(
		checkItemStyle,
		style.When(
			style.Parent(style.Attribute(withChecks, "")),
			style.PaddingLeft(style.Px(46)),
		),
	)

	menuCheckStyle = style.New(
		style.Flex(0, 0, style.Auto),
		style.Width(style.Px(14)),

		style.When(
			style.Parent(style.Attribute("aria-checked", "false")),
			style.Visibility(style.VisibilityHidden),
		),
	)

	menuLabelStyle = style.New(
		style.Flex(1, 1, style.Percent(0)),
	)

	// menuAsideStyle is that of a shortcut, and of a submenu's arrow.
	menuAsideStyle = style.New(
		style.Color(style.Var(MutedColor)),
	)
)

// menuLook is what the menu's own style does not say: how a menu and its items are laid
// out, as a style cannot ask whether an element is hidden, and that a closed menu shows
// nothing, whatever display a program gives it.
func menuLook() []rule {
	menu := selector.Class("kit-menu")

	return []rule{
		typed(shownOf("kit-menu"),
			style.Display(style.DisplayFlex),
		).also(shownOf("kit-menu-item")),
		typed(menu.Not(selector.Any().Attr(selector.Attr("open"))),
			style.Display(style.DisplayNone),
		),
		typed(menu.Child(selector.Class("kit-separator")),
			style.MarginXY(style.Px(2), style.Px(4)),
		),
		typed(selector.Class("kit-menu-button"),
			style.Position(style.PositionRelative),
		),
	}
}

// shownOf is the elements of class that no hidden attribute hides, with no weight.
func shownOf(class string) selector.Subject {
	hidden := selector.Any().Attr(selector.Attr("hidden"))

	return selector.Any().Where(selector.Class(class).Not(hidden))
}
