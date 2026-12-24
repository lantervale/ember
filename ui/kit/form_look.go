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
		typed(form.Descendant(field),
			style.Width(style.Auto),
			style.MinWidth(style.Px(0)),
			style.JustifySelf(style.AlignStretch),
		),
		on(form.Class("kit-fixed-fields").Descendant(field),
			"width: var(--field-width)",
			"justify-self: start",
		),
		on(form.Child(selector.Class("kit-separator")),
			"grid-column: 1 / -1",
			"margin: 0",
		),
		typed(form.Descendant(choice),
			style.JustifySelf(style.AlignStart),
		),
		typed(form.Descendant(choice.Class("kit-fill")),
			style.JustifySelf(style.AlignStretch),
		),
	}
}
