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
		on(alert,
			"position: fixed",
			"inset: 0",
			"margin: auto",
			"min-width: 380px",
			"max-width: 460px",
			"padding: 18px 20px 16px",
			"background-color: var(--window-color)",
			"border: 1px solid var(--window-edge)",
			"border-radius: 12px",
			"box-shadow: 0 0 24px rgba(0, 0, 0, 0.5)",
			"color: var(--light-text)",
			"display: flex",
			"flex-direction: column",
			"align-items: center",
			"gap: 8px",
			"text-align: center",
		),
		// Author rules outrank the user-agent's: a closed alert is hidden here too.
		typed(alert.Not(selector.Any().Attr(selector.Attr("open"))),
			style.Display(style.DisplayNone),
		),
		on(selector.Class("kit-alert-icon"),
			"width: 40px",
			"height: 40px",
			"border-radius: 8px",
			"background-color: var(--window-bar)",
			"color: var(--accent-color)",
			"font-size: 22px",
			"line-height: 40px",
			"text-align: center",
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
