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
		on(toggle,
			"display: inline-flex",
			"align-items: baseline",
			"gap: 8px",
			"color: var(--light-text)",
		),
		typed(toggle.Child(anyTrack),
			style.AlignSelf(style.AlignCenter),
		),
		on(toggle.Hover(),
			"color: var(--accent-color)",
		),
		on(disabled,
			"color: var(--muted-color)",
		),

		typed(toggle.Child(track),
			style.Width(style.Px(34)),
			style.Height(style.Px(18)),
			style.Margin(style.Px(0)),
			style.Padding(style.Px(0)),
			style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
			style.BorderRadius(style.Px(9)),
			style.BackgroundColor(style.Hex("#3a332c")),
			style.Color(style.Hex("#f4ede4")),
		),
		on(toggle.Child(track.Checked()),
			"background-color: var(--accent-color)",
		),
		on(toggle.Hover().Child(track),
			"box-shadow: inset 0 0 0 1px var(--accent-color)",
		),
		on(toggle.Child(track.FocusVisible()),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 1px",
		),
		typed(toggle,
			style.Cursor(style.CursorPointer),
		).also(toggle.Child(anyTrack)),
		typed(disabled,
			style.Cursor(style.CursorDefault),
		).also(disabled.Child(anyTrack)),
	}
}
