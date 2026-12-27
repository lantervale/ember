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
		typed(thumbnails,
			style.Display(style.DisplayGrid),
			style.GridTemplateColumns(style.AutoFill(style.TrackOf(style.Px(118)))),
			style.GridAutoRows(style.TrackOf(style.Px(112))),
			style.Padding(style.Px(6)),
			style.OverflowY(style.OverflowAuto),
			style.MinHeight(style.Px(0)),
			style.BackgroundColor(style.Hex("#1f1b18")),
			style.Border(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
			style.BorderRadius(style.Px(6)),
			style.Color(style.Var(LightTextColor)),
			style.FontSize(style.Px(13)),
			style.TextShadow(style.NoShadow),
		),
		typed(thumbnails.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-2)),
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
		typed(selected,
			style.BackgroundColor(style.RGBA(255, 158, 46, 0.12)),
			style.Outline(style.Px(1.5), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-1.5)),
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
			style.TextOverflow(style.TextOverflowEllipsis),
		),
		typed(selected.Child(name),
			style.FontWeight(style.WeightBold),
		),
		typed(disabled.Child(name),
			style.Color(style.Var(MutedColor)),
		),
		typed(disabled.Child(picture),
			style.Opacity(0.35),
		),
	}
}
