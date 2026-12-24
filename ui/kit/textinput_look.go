package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func textInputLook() []rule {
	field := selector.Class("kit-text-input")
	search := field.Class("kit-search")
	searchField := selector.Class("kit-search-field")

	return []rule{
		on(field,
			"width: 200px",
			"min-width: 80px",
			"padding: 4px 7px",
			"border: 1px solid var(--border-color)",
			"border-radius: 4px",
			"background-color: rgba(40, 33, 25, 0.95)",
			"color: var(--light-text)",
			"caret-color: var(--accent-color)",
		),
		on(field.Placeholder(),
			"color: var(--muted-color)",
		),
		typed(field.Hover(),
			style.BorderColor(style.Hex("#cdb58f")),
		),
		on(field.Focus(),
			"border-color: var(--accent-color)",
		),
		// A read-only field keeps a dimmed border and shows no caret; a disabled one is greyed as a
		// disabled button.
		typed(field.Attr(selector.Attr("readonly")),
			style.BorderColor(style.RGBA(173, 151, 115, 0.45)),
			style.CaretColor(style.Transparent),
		),
		on(field.Disabled(),
			"border-color: rgba(173, 151, 115, 0.45)",
			"background-color: var(--disabled-color)",
			"color: var(--muted-color)",
		),
		on(field.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 0",
		),
		typed(search,
			style.PaddingLeft(style.Px(25)),
			style.BackgroundImage(style.Picture("images/magnifier.png")),
			style.BackgroundRepeat(style.NoRepeat),
			style.BackgroundPosition(style.FromStart(style.Px(6)), style.Centered),
		),
		// The search field's clear button: a muted disc with an × in the window colour, at the
		// field's right.
		typed(searchField,
			style.Position(style.PositionRelative),
			style.Display(style.DisplayInlineBlock),
		),
		typed(searchField.Child(search),
			style.PaddingRight(style.Px(25)),
		),
		on(selector.Class("kit-search-clear"),
			"position: absolute",
			"right: 6px",
			"top: 50%",
			"margin-top: -7px",
			"width: 14px",
			"height: 14px",
			"padding: 0",
			"border: 0",
			"border-radius: 50%",
			"background-color: var(--muted-color)",
			"color: var(--window-color)",
			"font-size: 13px",
			"line-height: 14px",
			"text-align: center",
			"text-shadow: none",
		),
	}
}
