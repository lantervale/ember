package kit

import "github.com/lantervale/ember/ui/selector"

func scrollLook() []rule {
	scroll := selector.Class("kit-scroll")

	return []rule{
		on(scroll,
			"display: block",
			"overflow: auto",
			"min-width: 0",
			"min-height: 0",
		),

		// Kit's dark screens draw their scrolling boxes' bars in Chrome's dark classic look:
		// color-scheme on the boxes, not the root, whose dark scheme would paint the canvas over the
		// game.
		on(scroll,
			"color-scheme: dark",
		).also(
			selector.Class("kit-text-area"),
			selector.Class("kit-table"),
			selector.Class("kit-sidebar"),
			selector.Class("kit-thumbnails"),
		),
	}
}
