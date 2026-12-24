package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func textAreaLook() []rule {
	area := selector.Class("kit-text-area")

	return []rule{
		on(area,
			"width: 240px",
			"min-width: 120px",
			"height: 102px",
			"padding: 5px 7px",
			"line-height: 18px",
			"border: 1px solid var(--border-color)",
			"border-radius: 4px",
			"background-color: rgba(40, 33, 25, 0.95)",
			"color: var(--light-text)",
			"caret-color: var(--accent-color)",
			"white-space: pre-wrap",
			"overflow: auto",
			"resize: none",
		),
		typed(area.Class("kit-no-wrap"),
			style.WhiteSpace(style.WhiteSpacePre),
		),
		on(area.Placeholder(),
			"color: var(--muted-color)",
		),
		typed(area.Hover(),
			style.BorderColor(style.Hex("#cdb58f")),
		),
		on(area.Focus(),
			"border-color: var(--accent-color)",
		),
		// A read-only field keeps a dimmed border and shows no caret; a disabled one is greyed as a
		// disabled button.
		typed(area.Attr(selector.Attr("readonly")),
			style.BorderColor(style.RGBA(173, 151, 115, 0.45)),
			style.CaretColor(style.Transparent),
		),
		on(area.Disabled(),
			"border-color: rgba(173, 151, 115, 0.45)",
			"background-color: var(--disabled-color)",
			"color: var(--muted-color)",
		),
		on(area.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 0",
		),
	}
}
