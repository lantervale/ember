package kit

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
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
		on(well.Child(table),
			"width: 100%",
			"border-spacing: 0",
		),
		on(well.Child(table.FocusVisible()),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: -2px",
		),
		on(well.Class("kit-no-header").Descendant(selector.Tag("thead")),
			"display: none",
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
		on(well.Descendant(cell),
			"padding: 4px 8px",
			"white-space: nowrap",
		),
		on(well.Descendant(title.Class("kit-right")),
			"text-align: right",
		).also(well.Descendant(cell.Class("kit-right"))),
		on(well.Descendant(title.Class("kit-center")),
			"text-align: center",
		).also(well.Descendant(cell.Class("kit-center"))),
		on(row.NthChild(2, 0),
			"background-color: rgba(255, 255, 255, 0.025)",
		),
		on(row.Hover(),
			"background-color: rgba(255, 255, 255, 0.05)",
		),
		on(selected.Child(cell),
			"background-color: #e0a040",
			"color: #2a1a08",
		),
		on(selected.Child(cell.FirstChild()),
			"border-top-left-radius: 4px",
			"border-bottom-left-radius: 4px",
		),
		on(selected.Child(cell.LastChild()),
			"border-top-right-radius: 4px",
			"border-bottom-right-radius: 4px",
		),
		on(row.Attr(selector.Attr("aria-disabled").Equals("true")).Child(cell),
			"color: #6b635a",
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
		on(well.Descendant(title.Attr(selector.Attr("aria-sort"))),
			"padding-right: 22px",
		),
		on(ascending,
			"background-repeat: no-repeat",
			"background-size: 8px 4px",
			"background-position: right 10px center",
		).also(descending),
		on(ascending,
			"background-image: url(images/sort-up.png)",
		),
		on(descending,
			"background-image: url(images/sort-down.png)",
		),
		// The old ember/ui's 1px separators between the titles.
		on(well.Descendant(title.Not(selector.Any().FirstChild())),
			"border-left: 1px solid var(--window-edge)",
		),
		// The titles stay above the rows as they scroll, as the old ember/ui's do.
		on(well.Descendant(selector.Tag("thead")).Descendant(title),
			"position: sticky",
			"top: 0",
			"z-index: 1",
			"background-color: #1f1b18",
		),
	}
}
