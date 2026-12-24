package kit

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// tableLook draws a dark rounded well, muted 11px titles, 13px rows striped faintly, the
// selected one an amber band.
func tableLook() []rule {
	return slices.Concat(
		tableBoxLook(),
		tableRowsLook(),
		tableTitlesLook(),
	)
}

// tableBoxLook draws the well, its caption and its footer.
func tableBoxLook() []rule {
	well := selector.Class("kit-table")
	table := selector.Tag("table")
	caption := selector.Tag("caption")
	title := selector.Tag("th")
	cell := selector.Tag("td")

	return []rule{
		on(well,
			"overflow: auto",
			"background-color: #1f1b18",
			"border: 1px solid var(--window-edge)",
			"border-radius: 6px",
			"color: var(--light-text)",
			"font-size: 13px",
			"text-shadow: none",
		),
		typed(well.Child(table),
			style.Width(style.Percent(100)),
			style.BorderSpacing(style.Px(0)),
		),
		on(well.Child(table.FocusVisible()),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: -2px",
		),
		typed(well.Class("kit-no-header").Descendant(selector.Tag("thead")),
			style.Display(style.DisplayNone),
		),
		// A caption over the titles, or under the rows with Below, ruled off; a footer's rows ruled
		// off under the body, muted.
		on(well.Descendant(caption),
			"padding: 6px 8px",
			"border-bottom: 1px solid var(--window-edge)",
			"font-size: 12px",
			"text-align: start",
		),
		on(well.Descendant(caption.Class("kit-below")),
			"caption-side: bottom",
			"border-bottom: none",
			"border-top: 1px solid var(--window-edge)",
		),
		on(well.Descendant(selector.Tag("tfoot")).Descendant(cell),
			"border-top: 1px solid var(--window-edge)",
			"color: var(--muted-color)",
		),
		on(well.Descendant(title),
			"padding: 5px 8px",
			"color: var(--muted-color)",
			"font-size: 11px",
			"font-weight: normal",
			"text-align: left",
			"white-space: nowrap",
		),
	}
}

// tableRowsLook draws the cells and the rows.
func tableRowsLook() []rule {
	well := selector.Class("kit-table")
	title := selector.Tag("th")
	cell := selector.Tag("td")
	row := well.Descendant(selector.Tag("tbody")).Child(selector.Tag("tr"))
	selected := row.Attr(selector.Attr("aria-selected").Equals("true"))

	return []rule{
		typed(well.Descendant(cell),
			style.PaddingXY(style.Px(8), style.Px(4)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
		typed(well.Descendant(title.Class("kit-right")),
			style.TextAlign(style.TextAlignRight),
		).also(well.Descendant(cell.Class("kit-right"))),
		typed(well.Descendant(title.Class("kit-center")),
			style.TextAlign(style.TextAlignCenter),
		).also(well.Descendant(cell.Class("kit-center"))),
		typed(row.NthChild(2, 0),
			style.BackgroundColor(style.RGBA(255, 255, 255, 0.025)),
		),
		typed(row.Hover(),
			style.BackgroundColor(style.RGBA(255, 255, 255, 0.05)),
		),
		typed(selected.Child(cell),
			style.BackgroundColor(style.Hex("#e0a040")),
			style.Color(style.Hex("#2a1a08")),
		),
		typed(selected.Child(cell.FirstChild()),
			style.BorderTopLeftRadius(style.Px(4)),
			style.BorderBottomLeftRadius(style.Px(4)),
		),
		typed(selected.Child(cell.LastChild()),
			style.BorderTopRightRadius(style.Px(4)),
			style.BorderBottomRightRadius(style.Px(4)),
		),
		typed(row.Attr(selector.Attr("aria-disabled").Equals("true")).Child(cell),
			style.Color(style.Hex("#6b635a")),
		),
	}
}

// tableTitlesLook draws the columns' titles and their sort arrows.
func tableTitlesLook() []rule {
	well := selector.Class("kit-table")
	title := selector.Tag("th")
	ascending := well.Descendant(title.Attr(selector.Attr("aria-sort").Equals("ascending")))
	descending := well.Descendant(title.Attr(selector.Attr("aria-sort").Equals("descending")))

	return []rule{
		on(ascending,
			"color: var(--light-text)",
		).also(descending),
		// The sort arrow, the old ember/ui's 8×4 triangle at the title's right, drawn from a 2x
		// picture; the title keeps clear of it.
		typed(well.Descendant(title.Attr(selector.Attr("aria-sort"))),
			style.PaddingRight(style.Px(22)),
		),
		typed(ascending,
			style.BackgroundRepeat(style.NoRepeat),
			style.BackgroundSize(style.SizeOf(style.Px(8), style.Px(4))),
			style.BackgroundPosition(style.FromEnd(style.Px(10)), style.Centered),
		).also(descending),
		typed(ascending,
			style.BackgroundImage(style.Picture("images/sort-up.png")),
		),
		typed(descending,
			style.BackgroundImage(style.Picture("images/sort-down.png")),
		),
		// The old ember/ui's 1px separators between the titles.
		on(well.Descendant(title.Not(selector.Any().FirstChild())),
			"border-left: 1px solid var(--window-edge)",
		),
		// The titles stay above the rows as they scroll, as the old ember/ui's do.
		typed(well.Descendant(selector.Tag("thead")).Descendant(title),
			style.Position(style.PositionSticky),
			style.Top(style.Px(0)),
			style.ZIndex(1),
			style.BackgroundColor(style.Hex("#1f1b18")),
		),
	}
}
