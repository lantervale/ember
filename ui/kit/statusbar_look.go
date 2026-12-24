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
		on(bar.Child(selector.Class("kit-status")),
			"flex: 1",
			"font-size: 12px",
			"color: var(--muted-color)",
		),
		on(selector.Class("kit-status-dot"),
			"flex: none",
			"width: 8px",
			"height: 8px",
			"margin: 2px",
			"border-radius: 50%",
			"background-color: var(--accent-color)",
		),
	}
}
