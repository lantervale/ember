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
		typed(form,
			style.Display(style.DisplayGrid),
			style.GridTemplateColumns(style.VarInto(labelWidth, formColumns)),
			style.Gap(style.Px(10)),
			style.AlignItems(style.AlignCenter),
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
		typed(form.Class("kit-fixed-fields").Descendant(field),
			style.Width(style.Var(fieldWidth)),
			style.JustifySelf(style.AlignStart),
		),
		typed(form.Child(selector.Class("kit-separator")),
			style.GridColumn(style.Line(1), style.Line(-1)),
			style.Margin(style.Px(0)),
		),
		typed(form.Descendant(choice),
			style.JustifySelf(style.AlignStart),
		),
		typed(form.Descendant(choice.Class("kit-fill")),
			style.JustifySelf(style.AlignStretch),
		),
	}
}
