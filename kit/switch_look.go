package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// switchTrackStyle is that of a switch's track, its knob drawn by the engine in the text
// colour. The switch round it is laid out as a check (toggleStyle).
//
//nolint:gochecknoglobals // made once, shared by every switch
var switchTrackStyle = style.New(
	tickStyle,
	style.AlignSelf(style.AlignCenter),
	style.Width(style.Px(34)),
	style.Height(style.Px(18)),
	style.Margin(style.Px(0)),
	style.Padding(style.Px(0)),
	style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
	style.BorderRadius(style.Px(9)),
	style.BackgroundColor(style.Var(SwitchColor)),
	style.Color(style.Var(SwitchKnobColor)),
	style.Cursor(style.CursorPointer),

	style.When(
		style.Checked,
		style.BackgroundColor(style.Var(AccentColor)),
	),
	style.When(
		style.Parent(style.Hovered),
		style.BoxShadow(style.VarInto(AccentColor, innerRing(1))),
	),
	style.When(
		style.FocusShown,
		style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
		style.OutlineOffset(style.Px(1)),
	),
	style.When(
		style.Disabled,
		style.Cursor(style.CursorDefault),
	),
)

// switchLook lays a switch's track and its text in a row, as a style cannot ask whether an
// element is hidden.
func switchLook() []rule {
	return []rule{
		typed(shownOf("kit-switch"),
			style.Display(style.DisplayInlineFlex),
		),
	}
}
