package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func labelLook() []rule {
	label := selector.Class("kit-label")

	return []rule{
		typed(label,
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
		on(label.Class("kit-wrap"),
			"display: block",
			"white-space: normal",
			"overflow-wrap: anywhere",
		),
		on(label.Class("kit-truncate"),
			"display: block",
			"min-width: 0",
			"overflow: hidden",
			"text-overflow: ellipsis",
		),
		typed(label.Class("kit-center"),
			style.Display(style.DisplayBlock),
			style.TextAlign(style.TextAlignCenter),
		),
		typed(label.Class("kit-right"),
			style.Display(style.DisplayBlock),
			style.TextAlign(style.TextAlignRight),
		),

		on(selector.Class("kit-caps"),
			"font-size: 11px",
			"color: var(--muted-color)",
			"text-transform: uppercase",
		),
		on(selector.Class("kit-form-label"),
			"font-size: 13px",
			"color: var(--muted-color)",
		),
		on(selector.Class("kit-alert-title"),
			"font-size: 16px",
			"font-weight: bold",
			"color: var(--light-text)",
		),
		on(selector.Class("kit-alert-message"),
			"font-size: 13px",
			"color: var(--muted-color)",
		),
	}
}
