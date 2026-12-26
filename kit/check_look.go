package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// checkLook has the text set a check's baseline, so a check lines up with text
// and buttons beside it; the box stays centred.
func checkLook() []rule {
	check := selector.Class("kit-check")
	disabled := check.Class("kit-disabled")
	anyBox := selector.Class("kit-check-box")
	box := anyBox.Attr(selector.Attr("type").Equals("checkbox"))

	return []rule{
		typed(check,
			style.Display(style.DisplayInlineFlex),
			style.AlignItems(style.AlignBaseline),
			style.Gap(style.Px(8)),
			style.Color(style.Var(LightTextColor)),
		),
		typed(check.Child(anyBox),
			style.AlignSelf(style.AlignCenter),
		),
		typed(check.Hover(),
			style.Color(style.Var(AccentColor)),
		),
		typed(disabled,
			style.Color(style.Var(MutedColor)),
		),

		typed(check.Child(box),
			style.Width(style.Px(16)),
			style.Height(style.Px(16)),
			style.Margin(style.Px(0)),
			style.Padding(style.Px(0)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(3)),
			style.BackgroundColor(style.Var(ButtonColor)),
			style.Color(style.Transparent),
		),
		typed(check.Child(box.Checked()),
			style.BackgroundColor(style.Var(AccentColor)),
			style.BorderColor(style.Var(BorderColor)),
			style.BoxShadow(style.VarInto(ButtonColor, innerRing(3))),
		),
		typed(check.Hover().Child(box),
			style.BorderColor(style.Var(AccentColor)),
		),
		typed(check.Child(box.FocusVisible()),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(1)),
		),
		typed(disabled.Child(box),
			style.BackgroundColor(style.Var(DisabledColor)),
			style.BorderColor(style.Var(BorderColor)),
		),

		typed(check,
			style.Cursor(style.CursorPointer),
		).also(check.Child(anyBox)),
		typed(disabled,
			style.Cursor(style.CursorDefault),
		).also(disabled.Child(anyBox)),
	}
}
