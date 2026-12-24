package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// separatorLook replaces hr's own look, Chrome's included: a line of the border colour.
func separatorLook() []rule {
	separator := selector.Class("kit-separator")
	vertical := separator.Class("kit-vertical")

	return []rule{
		on(separator,
			"border: 0",
			"height: 1px",
			"margin: 4px 6px",
			"padding: 0",
			"background-color: var(--border-color)",
			"overflow: visible",
		),
		typed(separator.Class("kit-divider"),
			style.Margin(style.Px(0)),
		),
		// An hr doesn't stretch across a flex line, in Chrome as in ui: a vertical one is a line
		// tall.
		typed(vertical,
			style.Width(style.Px(1)),
			style.Height(style.Em(1)),
			style.MarginXY(style.Px(4), style.Px(0)),
			style.FlexShrink(0),
		),
		typed(vertical.Class("kit-divider"),
			style.Margin(style.Px(0)),
		),
	}
}
