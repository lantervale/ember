package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func imageLook() []rule {
	image := selector.Class("kit-image")

	return []rule{
		on(selector.Class("kit-color-rect"),
			"min-width: 0",
		),
		typed(selector.Class("kit-nine-patch"),
			style.Display(style.DisplayBlock),
		),
		on(image,
			"object-fit: fill",
		),
		on(image.Class("kit-keep"),
			"object-fit: none",
			"object-position: left top",
		),
		on(image.Class("kit-keep-centered"),
			"object-fit: none",
		),
		on(image.Class("kit-keep-aspect"),
			"object-fit: contain",
			"object-position: left top",
		),
		on(image.Class("kit-keep-aspect-centered"),
			"object-fit: contain",
		),
		on(image.Class("kit-keep-aspect-covered"),
			"object-fit: cover",
		),
		on(selector.Class("kit-tile-image"),
			"background-repeat: repeat",
			"background-position: left top",
		),
	}
}
