package kit

import "github.com/lantervale/ember/ui/selector"

func labelLook() []rule {
	label := selector.Class("kit-label")

	return []rule{
		on(label,
			"white-space: nowrap",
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
		on(label.Class("kit-center"),
			"display: block",
			"text-align: center",
		),
		on(label.Class("kit-right"),
			"display: block",
			"text-align: right",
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
