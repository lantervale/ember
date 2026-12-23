package kit

import "github.com/lantervale/ember/ui/selector"

func gridLook() []rule {
	return []rule{
		on(selector.Class("kit-grid"),
			"display: grid",
			"gap: 4px",
			"align-items: baseline",
		),
	}
}
