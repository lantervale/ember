package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func progressLook() []rule {
	return []rule{
		typed(selector.Class("kit-progress"),
			style.Position(style.PositionRelative),
			style.Width(style.Px(200)),
			style.Height(style.Px(20)),
		),
		on(selector.Tag("progress").Class("kit-progress-bar"),
			"display: block",
			"width: 100%",
			"height: 100%",
			"border: 1px solid var(--border-color)",
			"border-radius: 4px",
			"background-color: rgba(0, 0, 0, 0.7)",
			"accent-color: var(--accent-color)",
		),
		on(selector.Class("kit-progress-value"),
			"position: absolute",
			"top: 0",
			"right: 0",
			"bottom: 0",
			"left: 0",
			"display: flex",
			"align-items: center",
			"justify-content: center",
			"color: var(--light-text)",
			"text-shadow: 1px 1.5px rgba(0, 0, 0, 0.8)",
		),
	}
}
