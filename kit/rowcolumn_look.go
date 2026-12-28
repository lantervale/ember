package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // made once, shared by every row and column
var (
	rowBoxStyle = style.New(
		style.Gap(style.Px(4)),
	)

	columnBoxStyle = style.New(
		style.FlexDirection(style.FlexColumn),
		style.Gap(style.Px(4)),
	)
)

// rowColumnLook lays rows and columns out, and says what a class a program gives changes in
// one (JustifyEnd, Body) or in a child of one (Expand). A style asks no class, so these stay
// rules, which weigh nothing: any rule of a program wins over them.
func rowColumnLook() []rule {
	row := selector.Class("kit-row")
	column := selector.Class("kit-column")
	expand := selector.Class("kit-expand")
	fill := selector.Class("kit-fill")
	of := func(class string) selector.Subject { return selector.Any().Where(selector.Class(class)) }

	return []rule{
		typed(shownOf("kit-row"),
			style.Display(style.DisplayFlex),
		).also(shownOf("kit-column")),

		typed(selector.Any().Where(row.Child(expand)),
			style.FlexGrow(1),
		).also(selector.Any().Where(column.Child(expand))),
		typed(selector.Any().Where(row.Child(fill)),
			style.AlignSelf(style.AlignStretch),
		).also(selector.Any().Where(column.Child(fill))),

		typed(of("kit-toolbar"),
			style.Padding(style.Px(8)),
			style.Gap(style.Px(8)),
			style.AlignItems(style.AlignCenter),
		),
		typed(of("kit-body"),
			style.Padding(style.Px(16)),
			style.Gap(style.Px(8)),
		),
		typed(of("kit-footer"),
			style.Padding(style.Px(12)),
			style.Gap(style.Px(8)),
			style.AlignItems(style.AlignCenter),
		),

		typed(of("kit-justify-start"),
			style.JustifyContent(style.AlignFlexStart),
		),
		typed(of("kit-justify-center"),
			style.JustifyContent(style.AlignCenter),
		),
		typed(of("kit-justify-end"),
			style.JustifyContent(style.AlignFlexEnd),
		),
		typed(of("kit-justify-between"),
			style.JustifyContent(style.AlignSpaceBetween),
		),
		typed(of("kit-align-start"),
			style.AlignItems(style.AlignFlexStart),
		),
		typed(of("kit-align-center"),
			style.AlignItems(style.AlignCenter),
		),
		typed(of("kit-align-end"),
			style.AlignItems(style.AlignFlexEnd),
		),
	}
}
