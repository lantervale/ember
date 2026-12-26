package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// alertLook draws a window-coloured box with a soft dark glow, an icon, a centred title and
// message, buttons below.
func alertLook() []rule {
	alert := selector.Class("kit-alert")

	return []rule{
		// Centred in the window as a modal dialog is, also where only [open] shows it.
		typed(alert,
			style.Position(style.PositionFixed),
			style.Inset(style.Px(0)),
			style.Margin(style.Auto),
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
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(8)),
			style.TextAlign(style.TextAlignCenter),
		),
		// Author rules outrank the user-agent's: a closed alert is hidden here too.
		typed(alert.Not(selector.Any().Attr(selector.Attr("open"))),
			style.Display(style.DisplayNone),
		),
		typed(selector.Class("kit-alert-icon"),
			style.Width(style.Px(40)),
			style.Height(style.Px(40)),
			style.BorderRadius(style.Px(8)),
			style.BackgroundColor(style.Var(WindowBarColor)),
			style.Color(style.Var(AccentColor)),
			style.FontSize(style.Px(22)),
			style.LineHeight(style.LineHeightOf(style.Px(40))),
			style.TextAlign(style.TextAlignCenter),
		),
		typed(alert.Child(selector.Class("kit-alert-title")),
			style.Margin(style.Px(0)),
			style.OverflowWrap(style.OverflowWrapAnywhere),
		).also(alert.Child(selector.Class("kit-alert-message"))),
		typed(selector.Class("kit-alert-buttons"),
			style.Display(style.DisplayFlex),
			style.JustifyContent(style.AlignSpaceBetween),
			style.Gap(style.Px(8)),
			style.Width(style.Percent(100)),
			style.MarginTop(style.Px(8)),
		),
		typed(selector.Class("kit-alert-buttons-left"),
			style.Display(style.DisplayFlex),
			style.Gap(style.Px(8)),
		).also(selector.Class("kit-alert-buttons-right")),
	}
}
