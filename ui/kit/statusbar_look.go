package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// statusBarLook draws a muted 12px line, cut at its end, an accent dot at its right while
// something is unsaved.
func statusBarLook() []rule {
	bar := selector.Class("kit-status-bar")

	return []rule{
		typed(bar,
			style.Display(style.DisplayFlex),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(8)),
			style.MinWidth(style.Px(0)),
		),
		typed(bar.Child(selector.Class("kit-status")),
			style.Flex(1, 1, style.Percent(0)),
			style.FontSize(style.Px(12)),
			style.Color(style.Var(MutedColor)),
		),
		typed(selector.Class("kit-status-dot"),
			style.Flex(0, 0, style.Auto),
			style.Width(style.Px(8)),
			style.Height(style.Px(8)),
			style.Margin(style.Px(2)),
			style.BorderRadius(style.Percent(50)),
			style.BackgroundColor(style.Var(AccentColor)),
		),
	}
}
