package kit

import "github.com/lantervale/ember/ui/selector"

// tabsLook draws a centred segmented bar, the chosen tab filled with a tint rather than ringed,
// 16px above the page.
func tabsLook() []rule {
	bar := selector.Class("kit-tab-bar")
	viewToggle := selector.Class("kit-choice").Class("kit-view-toggle")
	item := selector.Class("kit-choice-item")

	return []rule{
		on(selector.Class("kit-tabs"),
			"display: flex",
			"flex-direction: column",
			"gap: 16px",
		),
		on(selector.Class("kit-tab-bar-row"),
			"display: flex",
			"justify-content: center",
		),
		on(bar.Child(item),
			"padding: 4px 10px",
		),
		on(bar.Child(item.Attr(selector.Attr("aria-selected").Equals("true"))),
			"background-color: #4a3826",
			"border-color: transparent",
			"color: var(--light-text)",
		),
		// The old ember/ui's FileDialog list/grid switch: a segmented Choice, the chosen cell a grey
		// tint.
		on(viewToggle.Child(item),
			"padding: 4px 8px",
		),
		on(viewToggle.Child(item.Attr(selector.Attr("aria-checked").Equals("true"))),
			"background-color: #4a423a",
			"border-color: transparent",
			"color: var(--light-text)",
		),
	}
}
