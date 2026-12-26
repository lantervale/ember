package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// choiceLook draws cells on the dark button box, the selected one hovered-coloured, ringed in
// the accent.
func choiceLook() []rule {
	choice := selector.Class("kit-choice")
	segmented := choice.Class("kit-segmented")
	filling := choice.Class("kit-fill")
	item := selector.Class("kit-choice-item")
	chosen := item.Attr(selector.Attr("aria-checked").Equals("true"))

	return []rule{
		typed(choice,
			style.Display(style.DisplayInlineFlex),
			style.Gap(style.Px(4)),
			style.Padding(style.Px(0)),
			style.BackgroundColor(style.Var(ButtonColor)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(4)),
		),
		typed(item,
			style.PaddingXY(style.Px(7), style.Px(3)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(4)),
			style.BackgroundColor(style.Transparent),
			style.Color(style.Var(LightTextColor)),
			style.FontSize(style.Var(FontSize)),
			style.LineHeight(style.LineHeightNormal),
			style.TextAlign(style.TextAlignCenter),
		),
		typed(item.Hover(),
			style.BackgroundColor(style.Var(HoverColor)),
		),
		typed(item.Active(),
			style.BackgroundColor(style.Var(ActiveColor)),
		),
		typed(chosen,
			style.BackgroundColor(style.Var(HoverColor)),
			style.Border(style.Px(2), style.BorderSolid, style.Var(AccentColor)),
			style.PaddingXY(style.Px(6), style.Px(2)),
			style.Color(style.Var(AccentColor)),
		),
		typed(item.Disabled(),
			style.BackgroundColor(style.Transparent),
			style.Color(style.Var(MutedColor)),
			style.BorderColor(style.RGBA(173, 151, 115, 0.45)),
		),
		typed(item.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(1)),
		),
		typed(segmented,
			style.Gap(style.Px(0)),
		),
		typed(segmented.Child(item),
			style.BorderColor(style.Transparent),
		),
		typed(segmented.Child(chosen),
			style.BorderColor(style.Var(AccentColor)),
		),
		typed(item,
			style.Cursor(style.CursorPointer),
		),
		typed(item.Disabled(),
			style.Cursor(style.CursorDefault),
		),
		typed(filling,
			style.Display(style.DisplayFlex),
		),
		typed(filling.Child(item),
			style.Flex(1, 1, style.Px(0)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
	}
}
