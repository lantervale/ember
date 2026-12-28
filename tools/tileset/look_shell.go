package main

import (
	"slices"

	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// shellLook lays the workspace out under the menu bar: the tiles, the
// editor over the status line, and the inspector's sections. The boxes
// the tile grid, the editor and the preview pane draw in only reserve
// room: transparent, and the pointer passes through them to the widget.
func shellLook() style.Stylesheet {
	rules := slices.Concat(
		workspaceRules(),
		inspectorWindowRules(),
		sectionRules(),
		seeThroughRules(),
		controlRules(),
	)

	return style.Sheet("shell", rules...)
}

// noBorder is an element without a border, whatever a sheet before gave it.
func noBorder() style.Group {
	return style.Border(style.Px(0), style.BorderNone, style.CurrentColor)
}

// workspaceRules are the tiles, the editor over its status line, and the room of the side.
func workspaceRules() []style.Ruleset {
	workspace := selector.ID("workspace")

	laid := style.Rule(
		workspace,
		style.Position(style.PositionAbsolute),
		style.Top(style.Px(30)),
		style.Left(style.Px(0)),
		style.Right(style.Px(0)),
		style.Bottom(style.Px(0)),
		style.Display(style.DisplayFlex),
		style.Gap(style.Px(12)),
		style.Padding(style.Px(12)),
	)

	left := style.Rule(
		workspace.Class("hidden"),
		style.Display(style.DisplayNone),
	)

	slot := style.Rule(
		selector.Class("slot"),
		style.PointerEvents(style.PointerEventsNone),
	)

	tiles := style.Rule(
		selector.Class("tiles"),
		style.Width(style.Px(250)),
		style.Flex(0, 0, style.Auto),
	)

	centre := style.Rule(
		selector.Class("centre"),
		style.Flex(1, 1, style.Px(0)),
		style.MinWidth(style.Px(260)),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.Gap(style.Px(8)),
	)

	editor := style.Rule(
		selector.Class("editor"),
		style.Flex(1, 1, style.Px(0)),
		style.MinHeight(style.Px(300)),
	)

	status := style.Rule(
		selector.Class("status"),
		style.Color(style.Var(kit.MutedColor)),
	)

	side := style.Rule(
		selector.Class("side"),
		style.Width(style.Px(440)),
		style.Flex(0, 0, style.Auto),
	)

	return []style.Ruleset{
		laid,
		left,
		slot,
		tiles,
		centre,
		editor,
		status,
		side,
	}
}

// inspectorWindowRules are the inspector, a window down the right side, see-through but for
// its sections and its footer.
func inspectorWindowRules() []style.Ruleset {
	window := selector.ID("inspector-window")

	placed := style.Rule(
		window,
		style.Top(style.Px(42)),
		style.Right(style.Px(12)),
		style.Bottom(style.Px(12)),
		style.Left(style.Auto),
		style.Margin(style.Px(0)),
		style.Width(style.Px(440)),
		style.Height(style.Auto),
		style.BackgroundColor(style.Transparent),
	)

	body := style.Rule(
		window.Child(selector.Class("kit-body")),
		style.Flex(1, 1, style.Px(0)),
		style.MinHeight(style.Px(0)),
		style.Padding(style.Px(0)),
		style.BackgroundColor(style.Transparent),
	)

	footer := style.Rule(
		window.Child(selector.Class("kit-footer")),
		style.JustifyContent(style.AlignSpaceBetween),
		style.AlignItems(style.AlignCenter),
		style.PaddingXY(style.Px(12), style.Px(6)),
		style.BorderTopLeftRadius(style.Px(0)),
		style.BorderTopRightRadius(style.Px(0)),
		style.BorderBottomRightRadius(style.Px(9)),
		style.BorderBottomLeftRadius(style.Px(9)),
		style.BackgroundColor(style.Var(kit.WindowColor)),
		style.FontSize(style.Px(11)),
		style.Color(style.Var(kit.MutedColor)),
	)

	return []style.Ruleset{
		placed,
		body,
		footer,
	}
}

// sectionRules are the inspector's sections, one under the other, and the filler under the
// last.
func sectionRules() []style.Ruleset {
	section := selector.Class("sections").Child(selector.Class("kit-panel"))

	sections := style.Rule(
		selector.Class("sections"),
		style.Flex(1, 1, style.Px(0)),
		style.MinHeight(style.Px(0)),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.OverflowX(style.OverflowHidden),
		style.OverflowY(style.OverflowAuto),
	)

	plain := style.Rule(
		section,
		style.Flex(0, 0, style.Auto),
		style.BackgroundColor(style.Var(kit.WindowColor)),
		noBorder(),
		style.BorderBottom(style.Px(1), style.BorderSolid, style.Var(kit.WindowEdgeColor)),
		style.BorderRadius(style.Px(0)),
	)

	filler := style.Rule(
		selector.Class("sections").Child(selector.Class("filler")),
		style.Flex(1, 0, style.Auto),
		style.BackgroundColor(style.Var(kit.WindowColor)),
	)

	title := style.Rule(
		section.Child(selector.Class("kit-panel-title")),
		style.PaddingXY(style.Px(12), style.Px(6)),
		style.BackgroundColor(style.Transparent),
		style.Color(style.Var(kit.LightTextColor)),
		style.FontSize(style.Px(13)),
		style.FontWeight(style.WeightBold),
	)

	body := style.Rule(
		selector.Class("section-body"),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.Gap(style.Px(10)),
		style.PaddingXY(style.Px(12), style.Px(4)),
		style.PaddingBottom(style.Px(12)),
	)

	return []style.Ruleset{
		sections,
		plain,
		filler,
		title,
		body,
	}
}

// seeThroughRules are the section whose slot shows the world behind it: only what stands
// round the slot has a ground.
func seeThroughRules() []style.Ruleset {
	seeThrough := selector.Class("sections").Child(selector.Class("kit-panel").Class("see-through"))
	content := selector.Class("see-through").Child(selector.Class("section-body"))
	roundTheSlot := content.Child(selector.Any().Not(selector.Class("slot")))

	section := style.Rule(
		seeThrough,
		style.BackgroundColor(style.Transparent),
	)

	ground := style.Rule(
		seeThrough.Child(selector.Class("kit-panel-title")),
		style.BackgroundColor(style.Var(kit.WindowColor)),
	).Also(roundTheSlot)

	body := style.Rule(
		content,
		style.Gap(style.Px(0)),
		style.Padding(style.Px(0)),
	)

	padded := style.Rule(
		roundTheSlot,
		style.PaddingXY(style.Px(12), style.Px(8)),
	)

	return []style.Ruleset{
		section,
		ground,
		body,
		padded,
	}
}

// controlRules are the preview, the sliders with their values and the dot of an edited
// tileset.
func controlRules() []style.Ruleset {
	preview := style.Rule(
		selector.Class("preview"),
		style.Height(style.Px(230)),
	)

	value := style.Rule(
		selector.Class("value"),
		style.Width(style.Px(48)),
		style.TextAlign(style.TextAlignRight),
	)

	sliderRow := style.Rule(
		selector.Class("slider-row"),
		style.Display(style.DisplayFlex),
		style.Gap(style.Px(8)),
		style.AlignItems(style.AlignCenter),
	)

	slider := style.Rule(
		selector.Class("slider-row").Child(selector.Class("kit-slider")),
		style.Flex(1, 1, style.Px(0)),
		style.MinWidth(style.Px(0)),
	)

	dot := style.Rule(
		selector.Class("edited-dot"),
		style.Width(style.Px(8)),
		style.Height(style.Px(8)),
		style.BorderRadius(style.Px(4)),
		style.BackgroundColor(style.Var(kit.AccentColor)),
	)

	clean := style.Rule(
		selector.Class("edited-dot").Class("clean"),
		style.Visibility(style.VisibilityHidden),
	)

	return []style.Ruleset{
		preview,
		value,
		sliderRow,
		slider,
		dot,
		clean,
	}
}
