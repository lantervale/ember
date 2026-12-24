package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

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

		typed(primary,
			style.BackgroundColor(style.Hex("#e0a040")),
			style.Color(style.Hex("#2a1a08")),
			style.TextShadow(style.NoShadow),
		),
		typed(primary.Hover(),
			style.BackgroundColor(style.Hex("#eab25a")),
		),
		typed(primary.Active(),
			style.BackgroundColor(style.Hex("#c88a2c")),
		),

		typed(destructive,
			style.BackgroundColor(style.Hex("#c8473d")),
			style.Color(style.Hex("#fff2ee")),
			style.TextShadow(style.NoShadow),
		),
		typed(destructive.Hover(),
			style.BackgroundColor(style.Hex("#d65a4f")),
			style.Color(style.Hex("#fff")),
		),
		typed(destructive.Active(),
			style.BackgroundColor(style.Hex("#a83a31")),
			style.Color(style.Hex("#fff")),
		),

		on(button.Disabled(),
			"background-color: var(--disabled-color)",
			"color: var(--muted-color)",
		),
		typed(button,
			style.Cursor(style.CursorPointer),
		),
		typed(button.Disabled(),
			style.Cursor(style.CursorDefault),
		),
	}
}
