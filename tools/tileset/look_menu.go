package main

import (
	"slices"

	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// menuLook pins the menu bar across the top of the window, and centres
// the shell's start card under it.
func menuLook() style.Stylesheet {
	rules := slices.Concat(
		barRules(),
		startRules(),
		recentRules(),
	)

	return style.Sheet("menus", rules...)
}

// barRules are the menu bar and the room under it, where the start card stands.
func barRules() []style.Ruleset {
	welcome := selector.ID("welcome")

	bar := style.Rule(
		selector.ID("menus"),
		style.Position(style.PositionAbsolute),
		style.Top(style.Px(0)),
		style.Left(style.Px(0)),
		style.Right(style.Px(0)),
		style.Height(style.Px(30)),
		style.BoxSizing(style.BorderBox),
		style.AlignItems(style.AlignCenter),
	)

	welcomed := style.Rule(
		welcome,
		style.Position(style.PositionAbsolute),
		style.Top(style.Px(30)),
		style.Left(style.Px(0)),
		style.Right(style.Px(0)),
		style.Bottom(style.Px(0)),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.AlignItems(style.AlignCenter),
	)

	above := style.Rule(
		welcome.Child(selector.Class("above")),
		style.Flex(1, 1, style.Percent(0)),
	)

	below := style.Rule(
		welcome.Child(selector.Class("below")),
		style.Flex(2, 1, style.Percent(0)),
	)

	left := style.Rule(
		welcome.Class("hidden"),
		style.Display(style.DisplayNone),
	)

	return []style.Ruleset{
		bar,
		welcomed,
		above,
		below,
		left,
	}
}

// startRules are the start card, its button and what is beside it.
func startRules() []style.Ruleset {
	welcome := selector.ID("welcome")

	card := style.Rule(
		welcome.Child(selector.Class("kit-card")),
		style.Width(style.Px(460)),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.Gap(style.Px(12)),
	)

	start := style.Rule(
		welcome.Descendant(selector.Class("start-row")),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignBaseline),
		style.Gap(style.Px(10)),
	)

	return []style.Ruleset{
		card,
		start,
	}
}

// recentRules are the tilesets opened last, each a row that lights under the pointer.
func recentRules() []style.Ruleset {
	recent := selector.ID("welcome").Descendant(selector.Class("recent"))
	row := selector.ID("welcome").Descendant(selector.Class("list-row"))

	list := style.Rule(
		recent,
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.Gap(style.Px(2)),
	)

	none := style.Rule(
		recent.Class("hidden"),
		style.Display(style.DisplayNone),
	)

	plain := style.Rule(
		row,
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignBaseline),
		style.Gap(style.Px(8)),
		style.MarginXY(style.Px(-8), style.Px(0)),
		style.PaddingXY(style.Px(8), style.Px(5)),
		style.Border(style.Px(1), style.BorderSolid, style.Transparent),
		style.BorderRadius(style.Px(4)),
		style.BackgroundColor(style.Transparent),
		style.Color(style.Var(kit.LightTextColor)),
		style.TextAlign(style.TextAlignLeft),
	)

	lit := style.Rule(
		row.Hover(),
		style.BackgroundColor(style.Var(kit.HoverColor)),
		style.BorderColor(style.Var(kit.BorderColor)),
	)

	focused := style.Rule(
		row.FocusVisible(),
		style.Outline(style.Px(1), style.OutlineSolid, style.Var(kit.AccentColor)),
		style.OutlineOffset(style.Px(-1)),
	)

	path := style.Rule(
		row.Child(selector.Class("path")),
		style.Flex(1, 1, style.Percent(0)),
		style.MinWidth(style.Px(0)),
	)

	return []style.Ruleset{
		list,
		none,
		plain,
		lit,
		focused,
		path,
	}
}
