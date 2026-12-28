package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// The style of a separator, a line of the border colour, and of the one that runs across
// without inset.
//
//nolint:gochecknoglobals // made once, shared by every separator
var (
	separatorStyle = style.New(
		style.Height(style.Px(1)),
		style.MarginXY(style.Px(6), style.Px(4)),
		style.BackgroundColor(style.Var(BorderColor)),

		// a vertical one is a line of text tall
		style.When(
			style.Attribute("aria-orientation", "vertical"),
			style.Width(style.Px(1)),
			style.Height(style.Em(1)),
			style.MarginXY(style.Px(4), style.Px(0)),
			style.FlexShrink(0),
		),
	)

	dividerStyle = style.New(
		style.Margin(style.Px(0)),
	)
)
