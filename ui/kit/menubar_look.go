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
		typed(bar,
			style.Display(style.DisplayFlex),
			style.PaddingXY(style.Px(4), style.Px(2)),
			style.BackgroundColor(style.Var(buttonColor)),
			style.Color(style.Var(lightText)),
		),
		typed(item,
			style.Position(style.PositionRelative),
			style.PaddingXY(style.Px(8), style.Px(2)),
			style.BorderRadius(style.Px(3)),
			style.Cursor(style.CursorDefault),
		),
		typed(item.Hover(),
			style.BackgroundColor(style.Var(hoverColor)),
			style.Color(style.Var(accentColor)),
		).also(item.Attr(selector.Attr("aria-expanded").Equals("true"))),
		typed(item.FocusVisible(),
			style.Outline(style.Px(1), style.OutlineSolid, style.Var(accentColor)),
			style.OutlineOffset(style.Px(-1)),
		),
		typed(item.Child(selector.Class("kit-menu")),
			style.Color(style.Var(lightText)),
		),
	}
}
