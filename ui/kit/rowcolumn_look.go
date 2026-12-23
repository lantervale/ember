package kit

import "github.com/lantervale/ember/ui/selector"

func rowColumnLook() []rule {
	row := selector.Class("kit-row")
	column := selector.Class("kit-column")
	expand := selector.Class("kit-expand")
	fill := selector.Class("kit-fill")

	return []rule{
		on(row,
			"display: flex",
			"gap: 4px",
		),
		on(column,
			"display: flex",
			"flex-direction: column",
			"gap: 4px",
		),

		on(row.Child(expand),
			"flex-grow: 1",
		).also(column.Child(expand)),
		on(row.Child(fill),
			"align-self: stretch",
		).also(column.Child(fill)),

		on(selector.Class("kit-justify-start"),
			"justify-content: flex-start",
		),
		on(selector.Class("kit-justify-center"),
			"justify-content: center",
		),
		on(selector.Class("kit-justify-end"),
			"justify-content: flex-end",
		),
		on(selector.Class("kit-justify-between"),
			"justify-content: space-between",
		),
		on(selector.Class("kit-align-start"),
			"align-items: flex-start",
		),
		on(selector.Class("kit-align-center"),
			"align-items: center",
		),
		on(selector.Class("kit-align-end"),
			"align-items: flex-end",
		),

		on(selector.Class("kit-toolbar"),
			"padding: 8px",
			"gap: 8px",
			"align-items: center",
		),
		on(selector.Class("kit-body"),
			"padding: 16px",
			"gap: 8px",
		),
		on(selector.Class("kit-footer"),
			"padding: 12px",
			"gap: 8px",
			"align-items: center",
		),
	}
}
