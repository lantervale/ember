package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// choiceLook draws cells on the dark button box, the selected one hovered-coloured, ringed in
// the accent.
func choiceLook() []rule {
	choice := selector.Class("kit-choice")
	segmented := choice.Class("kit-segmented")
	filling := choice.Class("kit-fill")
	item := selector.Class("kit-choice-item")
	chosen := item.Attr(selector.Attr("aria-checked").Equals("true"))

	return []rule{
		on(choice,
			"display: inline-flex",
			"gap: 4px",
			"padding: 0",
			"background-color: var(--button-color)",
			"border: 1px solid var(--border-color)",
			"border-radius: 4px",
		),
		on(item,
			"padding: 3px 7px",
			"border: 1px solid var(--border-color)",
			"border-radius: 4px",
			"background-color: transparent",
			"color: var(--light-text)",
			"font-size: var(--font-size)",
			"line-height: normal",
			"text-align: center",
		),
		on(item.Hover(),
			"background-color: var(--hover-color)",
		),
		on(item.Active(),
			"background-color: var(--active-color)",
		),
		on(chosen,
			"background-color: var(--hover-color)",
			"border: 2px solid var(--accent-color)",
			"padding: 2px 6px",
			"color: var(--accent-color)",
		),
		on(item.Disabled(),
			"background-color: transparent",
			"color: var(--muted-color)",
			"border-color: rgba(173, 151, 115, 0.45)",
		),
		on(item.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 1px",
		),
		typed(segmented,
			style.Gap(style.Px(0)),
		),
		typed(segmented.Child(item),
			style.BorderColor(style.Transparent),
		),
		on(segmented.Child(chosen),
			"border-color: var(--accent-color)",
		),
		typed(item,
			style.Cursor(style.CursorPointer),
		),
		typed(item.Disabled(),
			style.Cursor(style.CursorDefault),
		),
		typed(filling,
			style.Display(style.DisplayFlex),
		),
		typed(filling.Child(item),
			style.Flex(1, 1, style.Px(0)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
	}
}
