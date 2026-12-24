package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// shortcodesLook draws the shortcode suggestions: a panel under the field, above it when there
// is no room below (data-side, set by ui), each emoji then its :name: muted, the picked one
// hovered.
func shortcodesLook() []rule {
	suggestions := selector.Class("kit-suggestions")
	suggestion := selector.Class("ember-suggestion")

	return []rule{
		typed(selector.Class("kit-shortcode-field"),
			style.Position(style.PositionRelative),
			style.Display(style.DisplayInlineBlock),
		),
		on(suggestions,
			"position: absolute",
			"top: calc(100% + 4px)",
			"left: 0",
			"z-index: 200",
			"display: flex",
			"flex-direction: column",
			"width: 240px",
			"padding: 4px",
			"background-color: var(--panel-color)",
			"border: 1px solid var(--border-color)",
			"border-radius: 6px",
			"text-shadow: none",
		),
		typed(suggestions.Attr(selector.Attr("hidden")),
			style.Display(style.DisplayNone),
		),
		on(suggestions.Attr(selector.Attr("data-side").Equals("above")),
			"top: auto",
			"bottom: calc(100% + 4px)",
		),
		on(suggestion,
			"display: flex",
			"align-items: center",
			"gap: 6px",
			"height: calc(1em + 8px)",
			"padding: 0 6px",
			"border-radius: 4px",
			"white-space: nowrap",
		),
		on(suggestion.Attr(selector.Attr("aria-selected").Equals("true")),
			"background-color: var(--hover-color)",
		).also(suggestion.Hover()),
		typed(selector.Class("ember-suggestion-emoji"),
			style.Color(style.Hex("#fff")),
		),
		on(selector.Class("ember-suggestion-name"),
			"color: var(--muted-color)",
		),
	}
}
