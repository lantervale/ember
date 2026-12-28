package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// The style of a status bar and of its parts: a muted 12px line, an accent dot at its right
// while something is unsaved.
//
//nolint:gochecknoglobals // made once, shared by every bar
var (
	statusBarStyle = style.New(
		style.AlignItems(style.AlignCenter),
		style.Gap(style.Px(8)),
		style.MinWidth(style.Px(0)),
	)

	statusStyle = style.New(
		style.Flex(1, 1, style.Percent(0)),
		style.FontSize(style.Px(12)),
		style.Color(style.Var(MutedColor)),
	)

	statusDotStyle = style.New(
		style.Flex(0, 0, style.Auto),
		style.Width(style.Px(8)),
		style.Height(style.Px(8)),
		style.Margin(style.Px(2)),
		style.BorderRadius(style.Percent(50)),
		style.BackgroundColor(style.Var(AccentColor)),
	)
)

// statusBarLook lays the bar's parts in a row, as a style cannot ask whether an element is
// hidden.
func statusBarLook() []rule {
	return []rule{
		typed(shownOf("kit-status-bar"),
			style.Display(style.DisplayFlex),
		),
	}
}
