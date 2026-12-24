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
		typed(label.Class("kit-wrap"),
			style.Display(style.DisplayBlock),
			style.WhiteSpace(style.WhiteSpaceNormal),
			style.OverflowWrap(style.OverflowWrapAnywhere),
		),
		typed(label.Class("kit-truncate"),
			style.Display(style.DisplayBlock),
			style.MinWidth(style.Px(0)),
			style.Overflow(style.OverflowHidden),
			style.TextOverflow(style.TextEllipsis),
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
