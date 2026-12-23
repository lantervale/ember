package kit

import "github.com/lantervale/ember/ui/selector"

func buttonLook() []rule {
	button := selector.Class("kit-button")
	primary := button.Class("kit-primary")
	destructive := button.Class("kit-destructive")

	return []rule{
		on(button,
			"padding: 4px 10px",
			"border: 1px solid var(--border-color)",
			"border-radius: 4px",
			"background-color: var(--button-color)",
			"color: var(--light-text)",
			"text-shadow: 1px 1.5px rgba(0, 0, 0, 0.8)",
		),
		on(button.Hover(),
			"background-color: var(--hover-color)",
			"color: var(--accent-color)",
		),
		on(button.Active(),
			"background-color: var(--active-color)",
			"color: var(--accent-color)",
		),
		on(button.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 0",
		),

		on(primary,
			"background-color: #e0a040",
			"color: #2a1a08",
			"text-shadow: none",
		),
		on(primary.Hover(),
			"background-color: #eab25a",
		),
		on(primary.Active(),
			"background-color: #c88a2c",
		),

		on(destructive,
			"background-color: #c8473d",
			"color: #fff2ee",
			"text-shadow: none",
		),
		on(destructive.Hover(),
			"background-color: #d65a4f",
			"color: #fff",
		),
		on(destructive.Active(),
			"background-color: #a83a31",
			"color: #fff",
		),

		on(button.Disabled(),
			"background-color: var(--disabled-color)",
			"color: var(--muted-color)",
		),
		on(button,
			"cursor: pointer",
		),
		on(button.Disabled(),
			"cursor: default",
		),
	}
}
