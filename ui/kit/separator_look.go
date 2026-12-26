package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// separatorLook draws a line of the border colour.
func separatorLook() []rule {
	separator := selector.Class("kit-separator")
	vertical := separator.Class("kit-vertical")

	return []rule{
		typed(separator,
			style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
			style.Height(style.Px(1)),
			style.MarginXY(style.Px(6), style.Px(4)),
			style.Padding(style.Px(0)),
			style.BackgroundColor(style.Var(BorderColor)),
			style.Overflow(style.OverflowVisible),
		),
		typed(separator.Class("kit-divider"),
			style.Margin(style.Px(0)),
		),
		// A vertical one is a line of text tall.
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
