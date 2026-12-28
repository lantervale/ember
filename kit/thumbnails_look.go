package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// The style of thumbnails: a dark rounded well of 118×112 cells, each a faint rounded card,
// the selected one amber with an accent edge.
//
//nolint:gochecknoglobals // made once, shared by all thumbnails
var (
	thumbnailsStyle = style.New(
		darkBarsStyle,
		style.GridTemplateColumns(style.AutoFill(style.TrackOf(style.Px(118)))),
		style.GridAutoRows(style.TrackOf(style.Px(112))),
		style.Padding(style.Px(6)),
		style.OverflowY(style.OverflowAuto),
		style.MinHeight(style.Px(0)),
		style.BackgroundColor(style.Var(WellColor)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
		style.BorderRadius(style.Px(6)),
		style.Color(style.Var(LightTextColor)),
		style.FontSize(style.Px(13)),
		style.TextShadow(style.NoShadow),

		style.When(
			style.FocusShown,
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-2)),
		),
	)

	thumbnailStyle = style.New(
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

		style.When(
			style.Attribute("aria-selected", "true"),
			style.BackgroundColor(style.RGBA(255, 158, 46, 0.12)),
			style.Outline(style.Px(1.5), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-1.5)),
		),
	)

	thumbnailPictureStyle = style.New(
		style.Flex(0, 0, style.Auto),
		style.Width(style.Px(72)),
		style.Height(style.Px(46)),

		style.When(
			style.Parent(style.Attribute("aria-disabled", "true")),
			style.Opacity(0.35),
		),
	)

	thumbnailNameStyle = style.New(
		style.MarginTop(style.Px(10)),
		style.MaxWidth(style.Percent(100)),
		style.FontSize(style.Px(12)),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.Overflow(style.OverflowHidden),
		style.TextOverflow(style.TextEllipsis),

		style.When(
			style.Parent(style.Attribute("aria-selected", "true")),
			style.FontWeight(style.WeightBold),
		),
		style.When(
			style.Parent(style.Attribute("aria-disabled", "true")),
			style.Color(style.Var(MutedColor)),
		),
	)
)

// thumbnailsLook lays the well and its cells out, as a style cannot ask whether an element
// is hidden.
func thumbnailsLook() []rule {
	return []rule{
		typed(shownOf("kit-thumbnails"),
			style.Display(style.DisplayGrid),
		),
		typed(shownOf("kit-thumbnail"),
			style.Display(style.DisplayFlex),
		),
	}
}
