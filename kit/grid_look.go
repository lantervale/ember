package kit

import (
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // made once, shared by every grid
var gridStyle = style.New(
	style.Gap(style.Px(4)),
	style.AlignItems(style.AlignBaseline),
)

// gridLook lays a grid out, as a style cannot ask whether an element is hidden.
func gridLook() []rule {
	return []rule{
		typed(shownOf("kit-grid"),
			style.Display(style.DisplayGrid),
		),
	}
}
