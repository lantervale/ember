package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// formStyle is a grid of labels in the first column and fields in the second, 10px apart.
//
//nolint:gochecknoglobals // made once, shared by every form
var formStyle = style.New(
	style.GridTemplateColumns(style.VarInto(labelWidth, formColumns)),
	style.Gap(style.Px(10)),
	style.AlignItems(style.AlignCenter),
)

// formLook lays a form and its rows out, and says what being in a form changes in a label,
// a field and a separator, each of which has its own style: a label is right-aligned, a field
// stretched across its column. These rules weigh nothing, so any rule of a program wins over
// them, and a field with a width of its own keeps it.
func formLook() []rule {
	form := selector.Class("kit-form")
	field := selector.Class("kit-form-field")
	choice := selector.Class("kit-choice").Class("kit-form-field")
	either := selector.Any()

	return []rule{
		typed(shownOf("kit-form"),
			style.Display(style.DisplayGrid),
		),
		typed(shownOf("kit-form-row"),
			style.Display(style.DisplayContents),
		),
		typed(either.Where(form.Descendant(selector.Class("kit-form-label"))),
			style.TextAlign(style.TextAlignRight),
		),
		typed(either.Where(form.Descendant(field)),
			style.Width(style.Auto),
			style.MinWidth(style.Px(0)),
			style.JustifySelf(style.AlignStretch),
		),
		typed(either.Where(form.Class("kit-fixed-fields").Descendant(field)),
			style.Width(style.Var(fieldWidth)),
			style.JustifySelf(style.AlignStart),
		),
		typed(either.Where(form.Descendant(choice)),
			style.JustifySelf(style.AlignStart),
		),
		typed(either.Where(form.Descendant(choice.Class("kit-fill"))),
			style.JustifySelf(style.AlignStretch),
		),
		typed(either.Where(form.Child(selector.Class("kit-separator"))),
			style.GridColumn(style.Line(1), style.Line(-1)),
			style.Margin(style.Px(0)),
		),
	}
}
