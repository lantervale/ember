package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // made once, shared by all that scrolls
var (
	// darkBarsStyle has a box draw its bars in Chrome's dark classic look. It is given to the
	// boxes, not to the root, whose dark scheme would paint the canvas over the game.
	darkBarsStyle = style.New(
		style.ColorScheme(style.ColorSchemeDark),
	)

	scrollStyle = style.New(
		darkBarsStyle,
		style.Overflow(style.OverflowAuto),
		style.MinWidth(style.Px(0)),
		style.MinHeight(style.Px(0)),
	)
)

// scrollLook lays a scroll out, a block with a tooltip on it too.
func scrollLook() []rule {
	return []rule{
		typed(shownOf("kit-scroll"),
			style.Display(style.DisplayBlock),
		),
		typed(selector.Class("kit-table"),
			style.ColorScheme(style.ColorSchemeDark),
		),
	}
}
