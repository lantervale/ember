package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func scrollLook() []rule {
	scroll := selector.Class("kit-scroll")

	return []rule{
		typed(scroll,
			style.Display(style.DisplayBlock),
			style.Overflow(style.OverflowAuto),
			style.MinWidth(style.Px(0)),
			style.MinHeight(style.Px(0)),
		),

		// Kit's dark screens draw their scrolling boxes' bars in Chrome's dark classic look:
		// color-scheme on the boxes, not the root, whose dark scheme would paint the canvas over the
		// game.
		typed(scroll,
			style.ColorScheme(style.ColorSchemeDark),
		).also(
			selector.Class("kit-text-area"),
			selector.Class("kit-table"),
			selector.Class("kit-sidebar"),
			selector.Class("kit-thumbnails"),
		),
	}
}
