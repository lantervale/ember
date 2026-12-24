package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func gridLook() []rule {
	return []rule{
		typed(selector.Class("kit-grid"),
			style.Display(style.DisplayGrid),
			style.Gap(style.Px(4)),
			style.AlignItems(style.AlignBaseline),
		),
	}
}
