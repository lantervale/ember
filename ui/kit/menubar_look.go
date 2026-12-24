package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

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
		typed(item,
			style.Position(style.PositionRelative),
			style.PaddingXY(style.Px(8), style.Px(2)),
			style.BorderRadius(style.Px(3)),
			style.Cursor(style.CursorDefault),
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
