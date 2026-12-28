package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The style of a choice, cells on the dark button box, and of a cell, the selected one
// hovered-coloured, ringed in the accent.
//
//nolint:gochecknoglobals // made once, shared by every choice
var (
	choiceStyle = style.New(
		style.Gap(style.Px(4)),
		style.Padding(style.Px(0)),
		style.BackgroundColor(style.Var(ButtonColor)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
		style.BorderRadius(style.Px(4)),
	)

	choiceItemStyle = style.New(
		pressStyle,
		style.PaddingXY(style.Px(7), style.Px(3)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
		style.BorderRadius(style.Px(4)),
		style.BackgroundColor(style.Transparent),
		style.Color(style.Var(LightTextColor)),
		style.FontSize(style.Var(FontSize)),
		style.LineHeight(style.LineHeightNormal),
		style.Cursor(style.CursorPointer),

		style.When(
			style.Hovered,
			style.BackgroundColor(style.Var(HoverColor)),
		),
		style.When(
			style.Pressed,
			style.BackgroundColor(style.Var(ActiveColor)),
		),
		style.When(
			style.Attribute("aria-checked", "true"),
			style.BackgroundColor(style.Var(HoverColor)),
			style.Border(style.Px(2), style.BorderSolid, style.Var(AccentColor)),
			style.PaddingXY(style.Px(6), style.Px(2)),
			style.Color(style.Var(AccentColor)),
		),
		style.When(
			style.Disabled,
			style.BackgroundColor(style.Transparent),
			style.Color(style.Var(MutedColor)),
			style.BorderColor(style.Var(DisabledBorderColor)),
			style.Cursor(style.CursorDefault),
		),
		style.When(
			style.FocusShown,
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(1)),
		),
	)
)

// choiceLook is what the class of a choice changes in it and in its items: Segmented joins
// them, Fill stretches them. A style asks no class, so these stay rules, which weigh
// nothing: any rule of a program wins over them.
func choiceLook() []rule {
	choice := selector.Class("kit-choice")
	segmented := choice.Class("kit-segmented")
	filling := choice.Class("kit-fill")
	item := selector.Class("kit-choice-item")
	chosen := item.Attr(selector.Attr("aria-checked").Equals("true"))
	hidden := selector.Any().Attr(selector.Attr("hidden"))
	either := selector.Any()

	return []rule{
		typed(shownOf("kit-choice"),
			style.Display(style.DisplayInlineFlex),
		),
		typed(either.Where(segmented),
			style.Gap(style.Px(0)),
		),
		typed(either.Where(segmented.Child(item)),
			style.BorderColor(style.Transparent),
		),
		typed(either.Where(segmented.Child(chosen)),
			style.BorderColor(style.Var(AccentColor)),
		),
		typed(either.Where(filling.Not(hidden)),
			style.Display(style.DisplayFlex),
		),
		typed(either.Where(filling.Child(item)),
			style.Flex(1, 1, style.Px(0)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
	}
}
