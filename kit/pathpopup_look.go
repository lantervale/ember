package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// pathPopUpLook draws a folder glyph, the folder in bold, the two above it dimmer, cut at 300px.
func pathPopUpLook() []rule {
	popUp := selector.Class("kit-path-pop-up")
	folderTab := selector.Class("kit-folder-tab")
	folderBody := selector.Class("kit-folder-body")

	return []rule{
		typed(popUp,
			style.Display(style.DisplayInlineFlex),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(6)),
			style.MaxWidth(style.Px(340)),
		),
		typed(selector.Class("kit-folder-glyph"),
			style.Position(style.PositionRelative),
			style.Flex(0, 0, style.Auto),
			style.Width(style.Em(1)),
			style.Height(style.Em(1)),
		),
		typed(folderTab,
			style.Position(style.PositionAbsolute),
			style.Left(style.Px(1)),
			style.BackgroundColor(style.Hex("#c9a46e")),
		).also(folderBody),
		typed(folderTab,
			style.Top(style.Percent(18)),
			style.Width(style.Percent(42)),
			style.Height(style.Percent(20)),
			style.BorderRadius(style.Px(1.5)),
		),
		typed(folderBody,
			style.Top(style.Percent(30)),
			style.Width(style.Sum(style.Percent(100), style.Px(-2))),
			style.Height(style.Percent(56)),
			style.BorderRadius(style.Px(2)),
		),
		typed(selector.Class("kit-path-label"),
			style.Flex(0, 1, style.Auto),
			style.MinWidth(style.Px(0)),
			style.MaxWidth(style.Px(300)),
			style.Overflow(style.OverflowHidden),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
			style.TextOverflow(style.TextOverflowEllipsis),
		),
		typed(selector.Class("kit-path-name"),
			style.FontWeight(style.WeightBold),
		),
		typed(selector.Class("kit-path-rest"),
			style.Color(style.Var(MutedColor)),
			style.TextShadow(style.NoShadow),
		),
		typed(selector.Class("kit-pop-up-chevron"),
			style.Flex(0, 0, style.Auto),
			style.Color(style.Var(MutedColor)),
			style.TextShadow(style.NoShadow),
		),
		typed(popUp.Descendant(selector.Class("kit-menu-item")),
			style.Gap(style.Px(6)),
		),
		typed(selector.Class("kit-menu-check"),
			style.Flex(0, 0, style.Auto),
			style.Width(style.Px(14)),
		),
	}
}
