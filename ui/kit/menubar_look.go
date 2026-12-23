package kit

import "github.com/lantervale/ember/ui/selector"

// menuBarLook draws titles on the dark button colour, the open one hovered.
func menuBarLook() []rule {
	bar := selector.Class("kit-menu-bar")
	item := selector.Class("kit-menu-bar-item")

	return []rule{
		on(bar,
			"display: flex",
			"padding: 2px 4px",
			"background-color: var(--button-color)",
			"color: var(--light-text)",
		),
		on(item,
			"position: relative",
			"padding: 2px 8px",
			"border-radius: 3px",
			"cursor: default",
		),
		on(item.Hover(),
			"background-color: var(--hover-color)",
			"color: var(--accent-color)",
		).also(item.Attr(selector.Attr("aria-expanded").Equals("true"))),
		on(item.FocusVisible(),
			"outline: 1px solid var(--accent-color)",
			"outline-offset: -1px",
		),
		on(item.Child(selector.Class("kit-menu")),
			"color: var(--light-text)",
		),
	}
}
