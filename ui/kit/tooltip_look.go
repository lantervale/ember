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
		typed(tip.Class("kit-left"),
			style.Left(style.Auto),
			style.Right(style.Percent(100)),
			style.MarginLeft(style.Px(0)),
			style.MarginRight(style.Px(8)),
		),
		typed(tip.Class("kit-below"),
			style.Left(style.Px(0)),
			style.Top(style.Percent(100)),
			style.MarginLeft(style.Px(0)),
			style.MarginTop(style.Px(8)),
		),
		on(holder.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 2px",
		),
		// ui places a tip that would cross the window's edge: on the other side (data-side), else
		// held inside it (data-clamp).
		typed(tip.Attr(selector.Attr("data-side").Equals("left")),
			style.Left(style.Auto),
			style.Right(style.Percent(100)),
			style.MarginLeft(style.Px(0)),
			style.MarginRight(style.Px(8)),
		),
		typed(tip.Attr(selector.Attr("data-side").Equals("right")),
			style.Left(style.Percent(100)),
			style.Right(style.Auto),
			style.MarginLeft(style.Px(8)),
			style.MarginRight(style.Px(0)),
		),
		typed(tip.Attr(selector.Attr("data-side").Equals("above")),
			style.Top(style.Auto),
			style.Bottom(style.Percent(100)),
			style.MarginTop(style.Px(0)),
			style.MarginBottom(style.Px(8)),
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
