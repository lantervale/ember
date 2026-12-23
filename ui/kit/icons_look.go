package kit

import "github.com/lantervale/ember/ui/selector"

func iconLook() []rule {
	icon := selector.Class("kit-icon")

	return []rule{
		on(icon,
			"white-space: nowrap",
			"font-style: normal",
			"font-weight: normal",
		),
		on(icon.Class("kit-before"),
			"margin-right: 0.3em",
		),
	}
}
