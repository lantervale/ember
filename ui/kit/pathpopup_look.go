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
		on(popUp,
			"display: inline-flex",
			"align-items: center",
			"gap: 6px",
			"max-width: 340px",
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
		on(folderBody,
			"top: 30%",
			"width: calc(100% - 2px)",
			"height: 56%",
			"border-radius: 2px",
		),
		on(selector.Class("kit-path-label"),
			"flex: 0 1 auto",
			"min-width: 0",
			"max-width: 300px",
			"overflow: hidden",
			"white-space: nowrap",
			"text-overflow: ellipsis",
		),
		typed(selector.Class("kit-path-name"),
			style.FontWeight(style.WeightBold),
		),
		on(selector.Class("kit-path-rest"),
			"color: var(--muted-color)",
			"text-shadow: none",
		),
		on(selector.Class("kit-pop-up-chevron"),
			"flex: none",
			"color: var(--muted-color)",
			"text-shadow: none",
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
