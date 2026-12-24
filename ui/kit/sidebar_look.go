package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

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
		typed(sidebar.Class("kit-places"),
			style.BackgroundColor(style.Hex("#221e1b")),
		),
		typed(section,
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
		),
		on(title,
			"padding: 8px 8px 6px",
			"color: var(--muted-color)",
			"font-size: 10px",
			"letter-spacing: 1px",
			"text-transform: uppercase",
		),
		typed(section.Not(selector.Any().FirstChild()).Child(title),
			style.PaddingTop(style.Px(14)),
		),
		typed(item,
			style.Display(style.DisplayFlex),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(6)),
			style.PaddingXY(style.Px(8), style.Px(5)),
			style.BorderRadius(style.Px(5)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
			style.Cursor(style.CursorPointer),
		),
		typed(item.Hover(),
			style.BackgroundColor(style.RGBA(255, 255, 255, 0.05)),
		),
		typed(item.Attr(selector.Attr("aria-selected").Equals("true")),
			style.BackgroundColor(style.Hex("#4a3826")),
			style.Color(style.Hex("#fff")),
		),
		on(item.Attr(selector.Attr("aria-disabled").Equals("true")),
			"color: var(--muted-color)",
		),
	}
}
