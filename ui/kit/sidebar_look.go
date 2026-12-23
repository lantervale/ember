package kit

import "github.com/lantervale/ember/ui/selector"

// sidebarLook draws 13px places under muted capital titles, hovered faintly, the chosen one a
// brown band.
func sidebarLook() []rule {
	sidebar := selector.Class("kit-sidebar")
	section := selector.Class("kit-sidebar-section")
	title := selector.Class("kit-sidebar-title")
	item := selector.Class("kit-sidebar-item")

	return []rule{
		on(sidebar,
			"display: flex",
			"flex-direction: column",
			"min-width: 140px",
			"padding: 6px",
			"overflow: auto",
			"color: var(--light-text)",
			"font-size: 13px",
			"text-shadow: none",
		),
		on(sidebar.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: -2px",
		),
		on(sidebar.Class("kit-places"),
			"background-color: #221e1b",
		),
		on(section,
			"display: flex",
			"flex-direction: column",
		),
		on(title,
			"padding: 8px 8px 6px",
			"color: var(--muted-color)",
			"font-size: 10px",
			"letter-spacing: 1px",
			"text-transform: uppercase",
		),
		on(section.Not(selector.Any().FirstChild()).Child(title),
			"padding-top: 14px",
		),
		on(item,
			"display: flex",
			"align-items: center",
			"gap: 6px",
			"padding: 5px 8px",
			"border-radius: 5px",
			"white-space: nowrap",
			"cursor: pointer",
		),
		on(item.Hover(),
			"background-color: rgba(255, 255, 255, 0.05)",
		),
		on(item.Attr(selector.Attr("aria-selected").Equals("true")),
			"background-color: #4a3826",
			"color: #fff",
		),
		on(item.Attr(selector.Attr("aria-disabled").Equals("true")),
			"color: var(--muted-color)",
		),
	}
}
