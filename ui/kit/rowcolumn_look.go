package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func rowColumnLook() []rule {
	row := selector.Class("kit-row")
	column := selector.Class("kit-column")
	expand := selector.Class("kit-expand")
	fill := selector.Class("kit-fill")

	return []rule{
		typed(row,
			style.Display(style.DisplayFlex),
			style.Gap(style.Px(4)),
		),
		typed(column,
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
			style.Gap(style.Px(4)),
		),

		typed(row.Child(expand),
			style.FlexGrow(1),
		).also(column.Child(expand)),
		typed(row.Child(fill),
			style.AlignSelf(style.AlignStretch),
		).also(column.Child(fill)),

		typed(selector.Class("kit-justify-start"),
			style.JustifyContent(style.AlignFlexStart),
		),
		typed(selector.Class("kit-justify-center"),
			style.JustifyContent(style.AlignCenter),
		),
		typed(selector.Class("kit-justify-end"),
			style.JustifyContent(style.AlignFlexEnd),
		),
		typed(selector.Class("kit-justify-between"),
			style.JustifyContent(style.AlignSpaceBetween),
		),
		typed(selector.Class("kit-align-start"),
			style.AlignItems(style.AlignFlexStart),
		),
		typed(selector.Class("kit-align-center"),
			style.AlignItems(style.AlignCenter),
		),
		typed(selector.Class("kit-align-end"),
			style.AlignItems(style.AlignFlexEnd),
		),

		typed(selector.Class("kit-toolbar"),
			style.Padding(style.Px(8)),
			style.Gap(style.Px(8)),
			style.AlignItems(style.AlignCenter),
		),
		typed(selector.Class("kit-body"),
			style.Padding(style.Px(16)),
			style.Gap(style.Px(8)),
		),
		typed(selector.Class("kit-footer"),
			style.Padding(style.Px(12)),
			style.Gap(style.Px(8)),
			style.AlignItems(style.AlignCenter),
		),
	}
}
