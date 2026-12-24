package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// tooltipLook draws a panel beside its element, and the one ui shows for a title.
func tooltipLook() []rule {
	holder := selector.Class("kit-has-tooltip")
	tip := selector.Class("kit-tooltip")

	return []rule{
		// A box of its own (inline-block), so the tip has it as containing block.
		typed(holder,
			style.Position(style.PositionRelative),
			style.Display(style.DisplayInlineBlock),
		),
		// A tip doesn't take its element's look: it is a panel of its own.
		on(tip,
			"position: absolute",
			"left: 100%",
			"top: 0",
			"margin-left: 8px",
			"z-index: 100",
			"background-color: var(--panel-color)",
			"border: 1px solid var(--border-color)",
			"border-radius: 6px",
			"padding: 6px 8px",
			"color: var(--light-text)",
			"font-size: var(--font-size)",
			"font-weight: normal",
			"font-style: normal",
			"text-align: left",
			"white-space: nowrap",
			"letter-spacing: normal",
			"cursor: default",
		),
		// A tip shows only while its element is hovered or focused from the keys, whatever display a
		// game's own class gives it.
		typed(holder.Not(selector.Any().Hover()).Not(selector.Any().FocusVisible()).Child(tip),
			style.Display(style.DisplayNone),
		),
		on(tip.Class("kit-left"),
			"left: auto",
			"right: 100%",
			"margin-left: 0",
			"margin-right: 8px",
		),
		on(tip.Class("kit-below"),
			"left: 0",
			"top: 100%",
			"margin-left: 0",
			"margin-top: 8px",
		),
		on(holder.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 2px",
		),
		// ui places a tip that would cross the window's edge: on the other side (data-side), else
		// held inside it (data-clamp).
		on(tip.Attr(selector.Attr("data-side").Equals("left")),
			"left: auto",
			"right: 100%",
			"margin-left: 0",
			"margin-right: 8px",
		),
		on(tip.Attr(selector.Attr("data-side").Equals("right")),
			"left: 100%",
			"right: auto",
			"margin-left: 8px",
			"margin-right: 0",
		),
		on(tip.Attr(selector.Attr("data-side").Equals("above")),
			"top: auto",
			"bottom: 100%",
			"margin-top: 0",
			"margin-bottom: 8px",
		),
		on(tip.Attr(selector.Attr("data-clamp")),
			"left: var(--tip-x)",
			"top: var(--tip-y)",
			"right: auto",
			"bottom: auto",
			"margin: 0",
		),
		// The tooltip ui shows for a title attribute, in a tip's look.
		on(selector.Class("ember-title-tip"),
			"background-color: var(--panel-color)",
			"border: 1px solid var(--border-color)",
			"border-radius: 6px",
			"padding: 6px 8px",
			"color: var(--light-text)",
			"font-family: inherit",
			"font-size: var(--font-size)",
			"box-shadow: none",
		),
	}
}
