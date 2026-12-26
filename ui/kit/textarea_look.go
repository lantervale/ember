package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func textAreaLook() []rule {
	area := selector.Class("kit-text-area")

	return []rule{
		typed(area,
			style.Width(style.Px(240)),
			style.MinWidth(style.Px(120)),
			style.Height(style.Px(102)),
			style.PaddingXY(style.Px(7), style.Px(5)),
			style.LineHeight(style.LineHeightOf(style.Px(18))),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(4)),
			style.BackgroundColor(style.RGBA(40, 33, 25, 0.95)),
			style.Color(style.Var(LightTextColor)),
			style.CaretColor(style.Var(AccentColor)),
			style.WhiteSpace(style.WhiteSpacePreWrap),
			style.Overflow(style.OverflowAuto),
			style.Resize(style.ResizeNone),
		),
		typed(area.Class("kit-no-wrap"),
			style.WhiteSpace(style.WhiteSpacePre),
		),
		typed(area.Placeholder(),
			style.Color(style.Var(MutedColor)),
		),
		typed(area.Hover(),
			style.BorderColor(style.Hex("#cdb58f")),
		),
		typed(area.Focus(),
			style.BorderColor(style.Var(AccentColor)),
		),
		// A read-only field keeps a dimmed border and shows no caret; a disabled one is greyed as a
		// disabled button.
		typed(area.Attr(selector.Attr("readonly")),
			style.BorderColor(style.RGBA(173, 151, 115, 0.45)),
			style.CaretColor(style.Transparent),
		),
		typed(area.Disabled(),
			style.BorderColor(style.RGBA(173, 151, 115, 0.45)),
			style.BackgroundColor(style.Var(DisabledColor)),
			style.Color(style.Var(MutedColor)),
		),
		typed(area.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(0)),
		),
	}
}
