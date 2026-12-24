package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// checkLook has the text set a check's baseline, so a check lines up with text
// and buttons beside it; the box stays centred.
func checkLook() []rule {
	check := selector.Class("kit-check")
	disabled := check.Class("kit-disabled")
	anyBox := selector.Class("kit-check-box")
	box := anyBox.Attr(selector.Attr("type").Equals("checkbox"))

	return []rule{
		on(check,
			"display: inline-flex",
			"align-items: baseline",
			"gap: 8px",
			"color: var(--light-text)",
		),
		typed(check.Child(anyBox),
			style.AlignSelf(style.AlignCenter),
		),
		on(check.Hover(),
			"color: var(--accent-color)",
		),
		on(disabled,
			"color: var(--muted-color)",
		),

		on(check.Child(box),
			"width: 16px",
			"height: 16px",
			"margin: 0",
			"padding: 0",
			"border: 1px solid var(--border-color)",
			"border-radius: 3px",
			"background-color: var(--button-color)",
			"color: transparent",
		),
		on(check.Child(box.Checked()),
			"background-color: var(--accent-color)",
			"border-color: var(--border-color)",
			"box-shadow: inset 0 0 0 3px var(--button-color)",
		),
		on(check.Hover().Child(box),
			"border-color: var(--accent-color)",
		),
		on(check.Child(box.FocusVisible()),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 1px",
		),
		on(disabled.Child(box),
			"background-color: var(--disabled-color)",
			"border-color: var(--border-color)",
		),

		typed(check,
			style.Cursor(style.CursorPointer),
		).also(check.Child(anyBox)),
		typed(disabled,
			style.Cursor(style.CursorDefault),
		).also(disabled.Child(anyBox)),
	}
}
