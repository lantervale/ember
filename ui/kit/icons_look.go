package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func iconLook() []rule {
	icon := selector.Class("kit-icon")

	return []rule{
		on(icon,
			"white-space: nowrap",
			"font-style: normal",
			"font-weight: normal",
		),
		typed(icon.Class("kit-before"),
			style.MarginRight(style.Em(0.3)),
		),
	}
}
