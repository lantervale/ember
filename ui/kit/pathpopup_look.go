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
		on(selector.Class("kit-folder-glyph"),
			"position: relative",
			"flex: none",
			"width: 1em",
			"height: 1em",
		),
		on(folderTab,
			"position: absolute",
			"left: 1px",
			"background-color: #c9a46e",
		).also(folderBody),
		on(folderTab,
			"top: 18%",
			"width: 42%",
			"height: 20%",
			"border-radius: 1.5px",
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
		on(selector.Class("kit-path-name"),
			"font-weight: bold",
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
		on(selector.Class("kit-menu-check"),
			"flex: none",
			"width: 14px",
		),
	}
}
