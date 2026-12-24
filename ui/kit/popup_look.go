package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func popUpLook() []rule {
	popUp := selector.Tag("select").Class("kit-pop-up")

	return []rule{
		on(popUp,
			"padding: 4px 26px 4px 10px",
			"border: 1px solid var(--border-color)",
			"border-radius: 4px",
			"background-color: var(--button-color)",
			"background-image: url(images/chevron.png)",
			"background-position: right 9px center",
			"color: var(--light-text)",
			"accent-color: var(--hover-color)",
			"font-size: 13px",
			"text-shadow: 1px 1.5px rgba(0, 0, 0, 0.8)",
		),
		on(popUp.Hover(),
			"background-color: var(--hover-color)",
			"background-image: url(images/chevron-accent.png)",
			"color: var(--accent-color)",
		),
		on(popUp.Active(),
			"background-color: var(--active-color)",
			"background-image: url(images/chevron-accent.png)",
			"color: var(--accent-color)",
		),
		on(popUp.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 0",
		),
		typed(popUp,
			style.Cursor(style.CursorPointer),
		),
		typed(popUp.Disabled(),
			style.Cursor(style.CursorDefault),
		),
	}
}
