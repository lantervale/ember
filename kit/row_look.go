package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// The style of a row under a table's titles, and of its cells.
//
//nolint:gochecknoglobals // made once, shared by every row
var (
	rowStyle = style.New(
		style.When(
			style.Even,
			style.BackgroundColor(style.Var(RowStripeColor)),
		),
		style.When(
			style.Hovered,
			style.BackgroundColor(style.Var(RowHoverColor)),
		),
	)

	cellStyle = style.New(
		style.PaddingXY(style.Px(8), style.Px(4)),
		style.WhiteSpace(style.WhiteSpaceNoWrap),

		style.When(
			style.Parent(style.Attribute("aria-selected", "true")),
			style.BackgroundColor(style.Var(RowSelectedColor)),
			style.Color(style.Var(RowSelectedTextColor)),

			style.When(
				style.First,
				style.BorderTopLeftRadius(style.Px(4)),
				style.BorderBottomLeftRadius(style.Px(4)),
			),
			style.When(
				style.Last,
				style.BorderTopRightRadius(style.Px(4)),
				style.BorderBottomRightRadius(style.Px(4)),
			),
		),
		style.When(
			style.Parent(style.Attribute("aria-disabled", "true")),
			style.Color(style.Var(RowDimmedTextColor)),
		),
	)
)
