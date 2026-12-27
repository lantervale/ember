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
		typed(sidebar,
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
			style.MinWidth(style.Px(140)),
			style.Padding(style.Px(6)),
			style.Overflow(style.OverflowAuto),
			style.Color(style.Var(LightTextColor)),
			style.FontSize(style.Px(13)),
			style.TextShadow(style.NoShadow),
		),
		typed(sidebar.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-2)),
		),
		typed(sidebar.Class("kit-places"),
			style.BackgroundColor(style.Var(WindowColor)),
		),
		typed(section,
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
		),
		typed(title,
			style.PaddingTop(style.Px(8)),
			style.PaddingRight(style.Px(8)),
			style.PaddingBottom(style.Px(6)),
			style.PaddingLeft(style.Px(8)),
			style.Color(style.Var(MutedColor)),
			style.FontSize(style.Px(10)),
			style.LetterSpacing(style.Px(1)),
			style.TextTransform(style.TextTransformUppercase),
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
			style.BackgroundColor(style.Var(WindowEdgeColor)),
		),
		typed(item.Attr(selector.Attr("aria-selected").Equals("true")),
			style.BackgroundColor(style.Var(ButtonColor)),
			style.Color(style.Var(LightTextColor)),
		),
		typed(item.Attr(selector.Attr("aria-disabled").Equals("true")),
			style.Color(style.Var(MutedColor)),
		),
	}
}
