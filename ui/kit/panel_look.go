package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func panelLook() []rule {
	panel := selector.Class("kit-panel")
	card := panel.Class("kit-card")

	return []rule{
		on(panel,
			"display: block",
			"background-color: var(--panel-color)",
			"border: 1px solid var(--border-color)",
			"border-radius: 6px",
		),
		on(selector.Class("kit-panel-title"),
			"display: block",
			"padding: 4px 8px",
			"border-radius: 6px",
			"background-color: var(--hover-color)",
			"color: var(--accent-color)",
		),
		typed(selector.Tag("details").Class("kit-panel").Child(selector.Tag("summary").Class("kit-panel-title")),
			style.Display(style.DisplayListItem),
			style.Cursor(style.CursorPointer),
		),

		on(panel.Class("kit-checked"),
			"background-color: var(--hover-color)",
			"border: 2px solid var(--accent-color)",
		),
		typed(panel.Class("kit-glow"),
			style.BoxShadow(style.Shadow{
				Blur:   style.Px(12),
				Spread: style.Px(4),
				Color:  style.RGBA(0, 0, 0, 0.45),
			}),
		),

		on(card,
			"padding: 20px 24px",
			"border: 1px solid var(--window-edge)",
			"border-radius: 12px",
			"background-color: var(--window-color)",
			"box-shadow: 0 0 12px 4px rgba(0, 0, 0, 0.4)",
			"color: var(--light-text)",
			"text-align: left",
		),
		on(card.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 0",
		),
		typed(card,
			style.Cursor(style.CursorPointer),
		),
	}
}
