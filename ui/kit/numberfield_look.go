package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// numberFieldLook draws a narrow text input, without Chrome's spin buttons.
func numberFieldLook() []rule {
	field := selector.Class("kit-number-field")

	return []rule{
		on(field,
			"width: 72px",
			"min-width: 56px",
			"padding: 4px 7px",
			"border: 1px solid var(--border-color)",
			"border-radius: 4px",
			"background-color: rgba(40, 33, 25, 0.95)",
			"color: var(--light-text)",
			"appearance: textfield",
		),
		on(field.Placeholder(),
			"color: var(--muted-color)",
		),
		typed(field.Hover(),
			style.BorderColor(style.Hex("#cdb58f")),
		),
		on(field.Focus(),
			"border-color: var(--accent-color)",
		),
		// A read-only field keeps a dimmed border and shows no caret; a disabled one is greyed as a
		// disabled button.
		typed(field.Attr(selector.Attr("readonly")),
			style.BorderColor(style.RGBA(173, 151, 115, 0.45)),
			style.CaretColor(style.Transparent),
		),
		on(field.Disabled(),
			"border-color: rgba(173, 151, 115, 0.45)",
			"background-color: var(--disabled-color)",
			"color: var(--muted-color)",
		),
		on(field.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 0",
		),
	}
}
