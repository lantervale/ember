package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// The style of a path pop-up and of its parts: a folder glyph, the folder in bold, the two
// above it dimmer, cut at 300px.
//
//nolint:gochecknoglobals // made once, shared by every pop-up
var (
	pathPopUpStyle = style.New(
		buttonStyle,
		style.AlignItems(style.AlignCenter),
		style.Gap(style.Px(6)),
		style.MaxWidth(style.Px(340)),
	)

	pathLabelStyle = style.New(
		style.Flex(0, 1, style.Auto),
		style.MinWidth(style.Px(0)),
		style.MaxWidth(style.Px(300)),
		style.Overflow(style.OverflowHidden),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.TextOverflow(style.TextEllipsis),
	)

	pathNameStyle = style.New(
		style.FontWeight(style.WeightBold),
	)

	pathRestStyle = style.New(
		style.Color(style.Var(MutedColor)),
		style.TextShadow(style.NoShadow),
	)

	chevronStyle = style.New(
		style.Flex(0, 0, style.Auto),
		style.Color(style.Var(MutedColor)),
		style.TextShadow(style.NoShadow),
	)

	// folderItemStyle is that of a folder in the pop-up's menu.
	folderItemStyle = style.New(
		checkItemStyle,
		style.Gap(style.Px(6)),
	)
)

// The drawing of a folder: a tab over a body.
//
//nolint:gochecknoglobals // made once, shared by every folder
var (
	folderGlyphStyle = style.New(
		style.Position(style.PositionRelative),
		style.Flex(0, 0, style.Auto),
		style.Width(style.Em(1)),
		style.Height(style.Em(1)),
	)

	folderPartStyle = style.New(
		style.Position(style.PositionAbsolute),
		style.Left(style.Px(1)),
		style.BackgroundColor(style.Hex("#c9a46e")),
	)

	folderTabStyle = style.New(
		folderPartStyle,
		style.Top(style.Percent(18)),
		style.Width(style.Percent(42)),
		style.Height(style.Percent(20)),
		style.BorderRadius(style.Px(1.5)),
	)

	folderBodyStyle = style.New(
		folderPartStyle,
		style.Top(style.Percent(30)),
		style.Width(style.Sum(style.Percent(100), style.Px(-2))),
		style.Height(style.Percent(56)),
		style.BorderRadius(style.Px(2)),
	)
)

// pathPopUpLook lays the button's parts in a row, as a style cannot ask whether an element
// is hidden.
func pathPopUpLook() []rule {
	return []rule{
		typed(shownOf("kit-path-pop-up"),
			style.Display(style.DisplayInlineFlex),
		),
	}
}
