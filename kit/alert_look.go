package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// The style of an alert: a window-coloured box with a soft dark glow, an icon, a centred
// title and message, buttons below.
//
//nolint:gochecknoglobals // made once, shared by every alert
var (
	alertStyle = style.New(
		style.Position(style.PositionFixed),
		style.Inset(style.Px(0)),
		style.Margin(style.Auto),
		style.Width(style.FitContent),
		style.Height(style.FitContent),
		style.MinWidth(style.Px(380)),
		style.MaxWidth(style.Px(460)),
		style.PaddingTop(style.Px(18)),
		style.PaddingRight(style.Px(20)),
		style.PaddingBottom(style.Px(16)),
		style.PaddingLeft(style.Px(20)),
		style.BackgroundColor(style.Var(WindowColor)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
		style.BorderRadius(style.Px(12)),
		style.BoxShadow(style.Shadow{
			Blur:  style.Px(24),
			Color: style.RGBA(0, 0, 0, 0.5),
		}),
		style.Color(style.Var(LightTextColor)),
		style.FlexDirection(style.FlexColumn),
		style.AlignItems(style.AlignCenter),
		style.Gap(style.Px(8)),
		style.TextAlign(style.TextAlignCenter),
	)

	alertIconStyle = style.New(
		style.Width(style.Px(40)),
		style.Height(style.Px(40)),
		style.BorderRadius(style.Px(8)),
		style.BackgroundColor(style.Var(WindowBarColor)),
		style.Color(style.Var(AccentColor)),
		style.FontSize(style.Px(22)),
		style.LineHeight(style.LineHeightOf(style.Px(40))),
		style.TextAlign(style.TextAlignCenter),
	)

	// alertTextStyle is that of an alert's title and message, besides the look of each.
	alertTextStyle = style.New(
		style.OverflowWrap(style.OverflowWrapAnywhere),
	)

	alertButtonsStyle = style.New(
		style.JustifyContent(style.AlignSpaceBetween),
		style.Gap(style.Px(8)),
		style.Width(style.Percent(100)),
		style.MarginTop(style.Px(8)),
	)

	alertSideStyle = style.New(
		style.Gap(style.Px(8)),
	)
)

// alertLook lays an alert out, as a style cannot ask whether an element is hidden.
func alertLook() []rule {
	return []rule{
		typed(shownOf("kit-alert"),
			style.Display(style.DisplayFlex),
		).also(
			shownOf("kit-alert-buttons"),
			shownOf("kit-alert-buttons-left"),
			shownOf("kit-alert-buttons-right"),
		),
	}
}
