package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// The style of a check and of its box, and of the label a check and a switch share: the
// text sets its baseline, so either lines up with the text and the buttons beside it, its
// box or its track centred.
//
//nolint:gochecknoglobals // made once, shared by every check
var (
	toggleStyle = style.New(
		style.AlignItems(style.AlignBaseline),
		style.Gap(style.Px(8)),
		style.Color(style.Var(LightTextColor)),
		style.Cursor(style.CursorPointer),

		style.When(
			style.Hovered,
			style.Color(style.Var(AccentColor)),
		),
	)

	disabledToggleStyle = style.New(
		toggleStyle,
		style.Color(style.Var(MutedColor)),
		style.Cursor(style.CursorDefault),
	)

	checkBoxStyle = style.New(
		tickStyle,
		style.AlignSelf(style.AlignCenter),
		style.Width(style.Px(16)),
		style.Height(style.Px(16)),
		style.Margin(style.Px(0)),
		style.Padding(style.Px(0)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
		style.BorderRadius(style.Px(3)),
		style.BackgroundColor(style.Var(ButtonColor)),
		style.Color(style.Transparent),
		style.Cursor(style.CursorPointer),

		style.When(
			style.Checked,
			style.BackgroundColor(style.Var(AccentColor)),
			style.BoxShadow(style.VarInto(ButtonColor, innerRing(3))),
		),
		style.When(
			style.Parent(style.Hovered),
			style.BorderColor(style.Var(AccentColor)),
		),
		style.When(
			style.FocusShown,
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(1)),
		),
		style.When(
			style.Disabled,
			style.BackgroundColor(style.Var(DisabledColor)),
			style.BorderColor(style.Var(BorderColor)),
			style.Cursor(style.CursorDefault),
		),
	)
)

// checkLook lays a check's box and its text in a row, as a style cannot ask whether an
// element is hidden.
func checkLook() []rule {
	return []rule{
		typed(shownOf("kit-check"),
			style.Display(style.DisplayInlineFlex),
		),
	}
}
