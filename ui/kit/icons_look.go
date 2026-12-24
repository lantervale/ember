package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func iconLook() []rule {
	icon := selector.Class("kit-icon")

	return []rule{
		typed(icon,
			style.WhiteSpace(style.WhiteSpaceNoWrap),
			style.FontStyle(style.FontStyleNormal),
			style.FontWeight(style.WeightNormal),
		),
		typed(icon.Class("kit-before"),
			style.MarginRight(style.Em(0.3)),
		),
	}
}
