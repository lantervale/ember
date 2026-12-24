package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// formLook draws muted labels right-aligned in the first column, fields stretched across the
// second, 10px apart.
func formLook() []rule {
	form := selector.Class("kit-form")
	field := selector.Class("kit-form-field")
	choice := selector.Class("kit-choice").Class("kit-form-field")

	return []rule{
		on(form,
			"display: grid",
			"grid-template-columns: minmax(var(--label-width, 0px), max-content) minmax(0, 1fr)",
			"gap: 10px",
			"align-items: center",
		),
		typed(selector.Class("kit-form-row"),
			style.Display(style.DisplayContents),
		),
		typed(form.Descendant(selector.Class("kit-form-label")),
			style.TextAlign(style.TextAlignRight),
		),
		on(form.Descendant(field),
			"width: auto",
			"min-width: 0",
			"justify-self: stretch",
		),
		on(form.Class("kit-fixed-fields").Descendant(field),
			"width: var(--field-width)",
			"justify-self: start",
		),
		on(form.Child(selector.Class("kit-separator")),
			"grid-column: 1 / -1",
			"margin: 0",
		),
		on(form.Descendant(choice),
			"justify-self: start",
		),
		on(form.Descendant(choice.Class("kit-fill")),
			"justify-self: stretch",
		),
	}
}
