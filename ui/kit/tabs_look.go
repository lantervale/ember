package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// tabsLook draws a centred segmented bar, the chosen tab filled with a tint rather than ringed,
// 16px above the page.
func tabsLook() []rule {
	bar := selector.Class("kit-tab-bar")
	viewToggle := selector.Class("kit-choice").Class("kit-view-toggle")
	item := selector.Class("kit-choice-item")

	return []rule{
		typed(selector.Class("kit-tabs"),
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
			style.Gap(style.Px(16)),
		),
		typed(selector.Class("kit-tab-bar-row"),
			style.Display(style.DisplayFlex),
			style.JustifyContent(style.AlignCenter),
		),
		typed(bar.Child(item),
			style.PaddingXY(style.Px(10), style.Px(4)),
		),
		on(bar.Child(item.Attr(selector.Attr("aria-selected").Equals("true"))),
			"background-color: #4a3826",
			"border-color: transparent",
			"color: var(--light-text)",
		),
		// The old ember/ui's FileDialog list/grid switch: a segmented Choice, the chosen cell a grey
		// tint.
		typed(viewToggle.Child(item),
			style.PaddingXY(style.Px(8), style.Px(4)),
		),
		on(viewToggle.Child(item.Attr(selector.Attr("aria-checked").Equals("true"))),
			"background-color: #4a423a",
			"border-color: transparent",
			"color: var(--light-text)",
		),
	}
}
