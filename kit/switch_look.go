package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// switchLook lays a switch out as a check: the text sets the baseline, the track
// stays centred.
func switchLook() []rule {
	toggle := selector.Class("kit-switch")
	disabled := toggle.Class("kit-disabled")
	anyTrack := selector.Class("kit-switch-track")
	track := anyTrack.Attr(selector.Attr("type").Equals("checkbox")).Attr(selector.Attr("switch"))

	return []rule{
		typed(toggle,
			style.Display(style.DisplayInlineFlex),
			style.AlignItems(style.AlignBaseline),
			style.Gap(style.Px(8)),
			style.Color(style.Var(LightTextColor)),
		),
		typed(toggle.Child(anyTrack),
			style.AlignSelf(style.AlignCenter),
		),
		typed(toggle.Hover(),
			style.Color(style.Var(AccentColor)),
		),
		typed(disabled,
			style.Color(style.Var(MutedColor)),
		),

		typed(toggle.Child(track),
			style.Width(style.Px(34)),
			style.Height(style.Px(18)),
			style.Margin(style.Px(0)),
			style.Padding(style.Px(0)),
			style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
			style.BorderRadius(style.Px(9)),
			style.BackgroundColor(style.Var(ButtonColor)),
			style.Color(style.Var(LightTextColor)),
		),
		typed(toggle.Child(track.Checked()),
			style.BackgroundColor(style.Var(AccentColor)),
		),
		typed(toggle.Hover().Child(track),
			style.BoxShadow(style.VarInto(AccentColor, innerRing(1))),
		),
		typed(toggle.Child(track.FocusVisible()),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(1)),
		),
		typed(toggle,
			style.Cursor(style.CursorPointer),
		).also(toggle.Child(anyTrack)),
		typed(disabled,
			style.Cursor(style.CursorDefault),
		).also(disabled.Child(anyTrack)),
	}
}
