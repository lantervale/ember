package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// thumbnailsLook draws a dark rounded well of 118×112 cells, each a faint rounded card, the
// selected one amber with an accent edge.
func thumbnailsLook() []rule {
	thumbnails := selector.Class("kit-thumbnails")
	thumbnail := selector.Class("kit-thumbnail")
	selected := thumbnail.Attr(selector.Attr("aria-selected").Equals("true"))
	disabled := thumbnail.Attr(selector.Attr("aria-disabled").Equals("true"))
	picture := selector.Class("kit-thumbnail-picture")
	name := selector.Class("kit-thumbnail-name")

	return []rule{
		on(thumbnails,
			"display: grid",
			"grid-template-columns: repeat(auto-fill, 118px)",
			"grid-auto-rows: 112px",
			"padding: 6px",
			"overflow-y: auto",
			"min-height: 0",
			"background-color: #1f1b18",
			"border: 1px solid var(--window-edge)",
			"border-radius: 6px",
			"color: var(--light-text)",
			"font-size: 13px",
			"text-shadow: none",
		),
		on(thumbnails.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: -2px",
		),
		typed(thumbnail,
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
			style.AlignItems(style.AlignCenter),
			style.Margin(style.Px(5)),
			style.PaddingTop(style.Px(10)),
			style.PaddingRight(style.Px(6)),
			style.PaddingBottom(style.Px(0)),
			style.PaddingLeft(style.Px(6)),
			style.MinWidth(style.Px(0)),
			style.BorderRadius(style.Px(8)),
			style.BackgroundColor(style.RGBA(255, 255, 255, 0.03)),
		),
		on(selected,
			"background-color: rgba(255, 158, 46, 0.12)",
			"outline: 1.5px solid var(--accent-color)",
			"outline-offset: -1.5px",
		),
		typed(picture,
			style.Flex(0, 0, style.Auto),
			style.Width(style.Px(72)),
			style.Height(style.Px(46)),
		),
		typed(name,
			style.MarginTop(style.Px(10)),
			style.MaxWidth(style.Percent(100)),
			style.FontSize(style.Px(12)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
			style.Overflow(style.OverflowHidden),
			style.TextOverflow(style.TextEllipsis),
		),
		typed(selected.Child(name),
			style.FontWeight(style.WeightBold),
		),
		on(disabled.Child(name),
			"color: var(--muted-color)",
		),
		typed(disabled.Child(picture),
			style.Opacity(0.35),
		),
	}
}
