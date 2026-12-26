package look

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// layout places the HUD; adventure gives it its look.
func layout() style.Stylesheet {
	rules := slices.Concat(
		stageRules(),
		cardRules(),
		controlRules(),
		dialogRules(),
	)

	return style.Sheet("layout", rules...)
}

// stageRules are the page, the stage of the window's size, the column beside the board
// and its title.
func stageRules() []style.Ruleset {
	whole := style.Rule(
		selector.Tag("html"),
		style.Height(style.Percent(100)),
	).Also(selector.Tag("body"))

	centred := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
		style.Background(style.NoImage),
	)

	stage := style.Rule(
		selector.ID("stage"),
		style.Width(style.Px(width)),
		style.Height(style.Px(height)),
		style.FlexShrink(0),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignFlexEnd),
		style.PaddingRight(style.Px(16)),
		style.PointerEvents(style.PointerEventsNone),
	)

	side := style.Rule(
		selector.ID("side"),
		style.Width(style.Px(214)),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.Gap(style.Px(10)),
		style.PointerEvents(style.PointerEventsAuto),
	)

	title := style.Rule(
		selector.Class("title"),
		style.Height(style.Px(64)),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
	)

	return []style.Ruleset{
		whole,
		centred,
		stage,
		side,
		title,
	}
}

// cardRules are the small cards, side by side.
func cardRules() []style.Ruleset {
	stats := style.Rule(
		selector.Class("stats"),
		style.Display(style.DisplayFlex),
		style.Gap(style.Px(8)),
	)

	stat := style.Rule(
		selector.Class("stat"),
		style.Flex(1, 1, style.Percent(0)),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.Gap(style.Px(2)),
	)

	return []style.Ruleset{
		stats,
		stat,
	}
}

// controlRules are the list of the controls, with the keyboard's prompts or the pad's.
func controlRules() []style.Ruleset {
	withPad := selector.Tag("body").Class("gamepad")

	keys := style.Rule(
		selector.Class("keys"),
		style.Display(style.DisplayGrid),
		style.GridTemplateColumns(style.Repeat(2, style.Fr(1))),
		style.RowGap(style.Px(4)),
		style.ColumnGap(style.Px(6)),
	)

	key := style.Rule(
		selector.Class("key"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.Gap(style.Px(6)),
	)

	wideKey := style.Rule(
		selector.Class("key").Class("wide"),
		style.GridColumn(style.Line(1), style.Line(-1)),
	)

	prompts := style.Rule(
		selector.Class("prompts"),
		style.Display(style.DisplayFlex),
	)

	prompt := style.Rule(
		selector.Class("prompts").Descendant(selector.Tag("img")),
		style.Width(style.Px(32)),
		style.Height(style.Px(32)),
	)

	pad := style.Rule(
		selector.Class("pad"),
		style.Display(style.DisplayNone),
	)

	padInUse := style.Rule(
		withPad.Descendant(selector.Class("pad")),
		style.Display(style.DisplayFlex),
	)

	keyboardUnused := style.Rule(
		withPad.Descendant(selector.Class("kb")),
		style.Display(style.DisplayNone),
	)

	return []style.Ruleset{
		keys,
		key,
		wideKey,
		prompts,
		prompt,
		pad,
		padInUse,
		keyboardUnused,
	}
}

// dialogRules are the menu and the end of a game: their lines, settings and ranks.
func dialogRules() []style.Ruleset {
	over := style.Rule(
		selector.Tag("dialog").Class("over"),
		style.Width(style.Px(300)),
		style.Padding(style.Px(0)),
	)

	body := style.Rule(
		selector.Class("over-body"),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.AlignItems(style.AlignStretch),
		style.Gap(style.Px(8)),
	)

	text := style.Rule(
		selector.Class("over-title"),
		style.TextAlign(style.TextAlignCenter),
	).Also(selector.Class("over-message"))

	setting := style.Rule(
		selector.Class("setting"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignSpaceBetween),
		style.Gap(style.Px(10)),
	)

	settingName := style.Rule(
		selector.Class("setting-name"),
		style.Width(style.Px(60)),
	)

	volume := style.Rule(
		selector.Tag("input").Class("volume"),
		style.Flex(1, 1, style.Percent(0)),
		style.Height(style.Px(18)),
	)

	level := style.Rule(
		selector.Class("level"),
		style.Width(style.Px(40)),
		style.TextAlign(style.TextAlignRight),
	)

	ranks := style.Rule(
		selector.Class("ranks"),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.Gap(style.Px(4)),
	)

	rank := style.Rule(
		selector.Class("rank"),
		style.Display(style.DisplayFlex),
		style.Gap(style.Px(12)),
	)

	place := style.Rule(
		selector.Class("place"),
		style.Width(style.Px(20)),
	)

	points := style.Rule(
		selector.Class("points"),
		style.Flex(1, 1, style.Percent(0)),
	)

	return []style.Ruleset{
		over,
		body,
		text,
		setting,
		settingName,
		volume,
		level,
		ranks,
		rank,
		place,
		points,
	}
}
