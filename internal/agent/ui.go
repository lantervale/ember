package agent

import (
	"math"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// overThePage is a z-index no element of a page is over.
const overThePage = math.MaxInt32

// closedMenus hides a menu until it opens.
func closedMenus() []rule {
	return []rule{
		given(selector.Any().Attr(selector.Attr("role").Equals("menu")).Not(selector.Any().Attr(selector.Attr("open"))),
			style.Display(style.DisplayNone),
		),
	}
}

// neverDrawn says of the elements that have no box what a program that asks for their
// style is told.
func neverDrawn() []rule {
	return []rule{
		given(selector.Tag("script"),
			style.Display(style.DisplayNone),
		),
	}
}

// drawnByUI are the elements ui adds to a page: a title's tip, what a drag
// carries, the handles of a selection.
func drawnByUI() []rule {
	handle := selector.Class("ember-selection-handle")

	return []rule{
		given(selector.Class("ember-title-tip"),
			style.Position(style.PositionFixed),
			style.ZIndex(overThePage),
			noPointer(),
			style.Width(style.MaxContent),
			style.MaxWidth(style.Px(400)),
			padding(style.Px(3), style.Px(6), style.Px(3)),
			style.Border(style.Px(1), style.BorderSolid, style.Hex("#c8c8c8")),
			style.BorderRadius(style.Px(4)),
			style.BackgroundColor(style.Hex("#fff")),
			style.Color(style.Hex("#222")),
			font(style.Px(12), "sans-serif"),
			style.WhiteSpace(style.WhiteSpacePreLine),
			style.OverflowWrap(style.OverflowWrapBreakWord),
			style.BoxShadow(style.Shadow{
				Y:     style.Px(2),
				Blur:  style.Px(6),
				Color: style.RGBA(0, 0, 0, 0.2),
			}),
			unselectable(),
		),
		given(selector.Class("ember-drag-image"),
			style.Position(style.PositionFixed),
			style.ZIndex(overThePage),
			noPointer(),
			style.Width(style.MaxContent),
			style.MaxWidth(style.Px(300)),
			style.Overflow(style.OverflowHidden),
			style.WhiteSpace(style.WhiteSpacePre),
			style.Opacity(0.75),
			unselectable(),
		),
		given(handle,
			style.Position(style.PositionFixed),
			style.ZIndex(overThePage),
			style.Width(style.Px(20)),
			style.Height(style.Px(20)),
			style.BackgroundColor(style.Hex("#1a73e8")),
			unselectable(),
			style.BorderRadius(style.Percent(50)),
			style.BorderTopRightRadius(style.Px(0)),
		),
		given(handle.Attr(selector.Attr("data-side").Equals("end")),
			style.BorderRadius(style.Percent(50)),
			style.BorderTopLeftRadius(style.Px(0)),
		),
	}
}
