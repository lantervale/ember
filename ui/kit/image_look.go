package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func imageLook() []rule {
	image := selector.Class("kit-image")

	return []rule{
		typed(selector.Class("kit-color-rect"),
			style.MinWidth(style.Px(0)),
		),
		typed(selector.Class("kit-nine-patch"),
			style.Display(style.DisplayBlock),
		),
		typed(image,
			style.ObjectFit(style.FitFill),
		),
		on(image.Class("kit-keep"),
			"object-fit: none",
			"object-position: left top",
		),
		typed(image.Class("kit-keep-centered"),
			style.ObjectFit(style.FitNone),
		),
		on(image.Class("kit-keep-aspect"),
			"object-fit: contain",
			"object-position: left top",
		),
		typed(image.Class("kit-keep-aspect-centered"),
			style.ObjectFit(style.FitContain),
		),
		typed(image.Class("kit-keep-aspect-covered"),
			style.ObjectFit(style.FitCover),
		),
		on(selector.Class("kit-tile-image"),
			"background-repeat: repeat",
			"background-position: left top",
		),
	}
}
