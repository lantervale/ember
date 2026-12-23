package kit

import "github.com/lantervale/ember/ui/selector"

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
		on(selector.Tag("details").Class("kit-panel").Child(selector.Tag("summary").Class("kit-panel-title")),
			"display: list-item",
			"cursor: pointer",
		),

		on(panel.Class("kit-checked"),
			"background-color: var(--hover-color)",
			"border: 2px solid var(--accent-color)",
		),
		on(panel.Class("kit-glow"),
			"box-shadow: 0 0 12px 4px rgba(0, 0, 0, 0.45)",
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
		on(card,
			"cursor: pointer",
		),
	}
}
