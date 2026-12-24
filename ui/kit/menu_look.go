package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// menuLook draws a dark box, items hovered in the hover colour with the accent text.
func menuLook() []rule {
	menu := selector.Class("kit-menu")
	item := selector.Class("kit-menu-item")

	return []rule{
		on(menu,
			"position: absolute",
			"top: 100%",
			"left: 0",
			"z-index: 200",
			"display: flex",
			"flex-direction: column",
			"min-width: 150px",
			"padding: 4px",
			"background-color: rgb(52, 48, 44)",
			"border: 1px solid var(--border-color)",
			"border-radius: 4px",
			"color: var(--light-text)",
			"font-size: var(--font-size)",
			"font-weight: normal",
			"text-align: left",
			"white-space: nowrap",
		),
		// Author rules outrank the user-agent's: a closed menu is hidden here too.
		typed(menu.Not(selector.Any().Attr(selector.Attr("open"))),
			style.Display(style.DisplayNone),
		),
		on(item,
			"position: relative",
			"display: flex",
			"align-items: center",
			"gap: 24px",
			"padding: 2px 8px",
			"border: 1px solid transparent",
			"border-radius: 3px",
			"color: var(--light-text)",
			"cursor: default",
		),
		typed(item.Child(selector.Class("kit-menu-label")),
			style.Flex(1, 1, style.Percent(0)),
		),
		typed(item.Attr(selector.Attr("aria-checked").Equals("false")).Child(selector.Class("kit-menu-check")),
			style.Visibility(style.VisibilityHidden),
		),
		typed(menu.Class("kit-checks").Child(item.Not(selector.Any().Attr(selector.Attr("aria-checked")))),
			style.PaddingLeft(style.Px(46)),
		),
		on(item.Child(selector.Class("kit-shortcut")),
			"color: var(--muted-color)",
		).also(item.Child(selector.Class("kit-submenu-arrow"))),
		on(item.Hover(),
			"background-color: var(--hover-color)",
			"border-color: var(--border-color)",
			"color: var(--accent-color)",
		).also(item.Attr(selector.Attr("aria-expanded").Equals("true"))),
		on(item.FocusVisible(),
			"outline: 1px solid var(--accent-color)",
			"outline-offset: -1px",
		),
		on(item.Attr(selector.Attr("aria-disabled").Equals("true")),
			"color: var(--muted-color)",
			"background-color: transparent",
			"border-color: transparent",
		),
		typed(menu.Descendant(menu),
			style.Top(style.Px(-5)),
			style.Left(style.Percent(100)),
		),
		typed(menu.Child(selector.Class("kit-separator")),
			style.MarginXY(style.Px(2), style.Px(4)),
		),
		typed(selector.Class("kit-menu-button"),
			style.Position(style.PositionRelative),
		),
	}
}
