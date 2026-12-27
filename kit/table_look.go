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
	table := selector.Tag(gridName)
	caption := selector.Tag("caption")
	title := tableTitles()
	footer := well.Descendant(selector.Tag("tfoot"))

	return []rule{
		typed(well,
			style.Overflow(style.OverflowAuto),
			style.BackgroundColor(style.Hex("#1f1b18")),
			style.Border(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
			style.BorderRadius(style.Px(6)),
			style.Color(style.Var(LightTextColor)),
			style.FontSize(style.Px(13)),
			style.TextShadow(style.NoShadow),
		),
		typed(well.Child(table),
			style.Width(style.Percent(100)),
			style.BorderSpacing(style.Px(0)),
		),
		typed(well.Child(table.FocusVisible()),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-2)),
		),
		typed(well.Class("kit-no-header").Descendant(selector.Tag(titlesName)),
			style.Display(style.DisplayNone),
		),
		// A caption over the titles, or under the rows with Below, ruled off; a footer's rows ruled
		// off under the body, muted.
		typed(well.Descendant(caption),
			style.PaddingXY(style.Px(8), style.Px(6)),
			style.BorderBottom(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
			style.FontSize(style.Px(12)),
			style.TextAlign(style.TextAlignStart),
		),
		typed(well.Descendant(caption.Class("kit-below")),
			style.CaptionSide(style.CaptionBottom),
			style.BorderBottom(style.BorderMedium, style.BorderNone, style.CurrentColor),
			style.BorderTop(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
		),
		typed(footer,
			style.Set(RowStripeColor, style.RGBA(0, 0, 0, 0)),
			style.Set(RowHoverColor, style.RGBA(0, 0, 0, 0)),
		),
		typed(footer.Descendant(tableCells()),
			style.BorderTop(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
			style.Color(style.Var(MutedColor)),
		),
		typed(well.Descendant(title),
			style.PaddingXY(style.Px(8), style.Px(5)),
			style.Color(style.Var(MutedColor)),
			style.FontSize(style.Px(11)),
			style.FontWeight(style.WeightNormal),
			style.TextAlign(style.TextAlignLeft),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
	}
}

// What a row gives its cells.
//
//nolint:gochecknoglobals // as the palette
var (
	cellColor  = style.Custom("cell-color", style.RGBA(0, 0, 0, 0))
	cellCorner = style.Custom("cell-corner", style.Px(0))
)

// The style of a row under the titles, and of its cells.
//
//nolint:gochecknoglobals // made once, shared by every row
var (
	rowStyle = style.New(
		// a table inside a selected row has cells of its own
		style.Set(cellColor, style.RGBA(0, 0, 0, 0)),
		style.Set(cellCorner, style.Px(0)),

		style.When(
			style.Even,
			style.BackgroundColor(style.Var(RowStripeColor)),
		),
		style.When(
			style.Hovered,
			style.BackgroundColor(style.Var(RowHoverColor)),
		),
		style.When(
			style.Attribute("aria-selected", "true"),
			style.Color(style.Var(RowSelectedTextColor)),
			style.Set(cellCorner, style.Px(4)),
			style.SetFrom(cellColor, RowSelectedColor),
		),
		style.When(
			style.Attribute("aria-disabled", "true"),
			style.Color(style.Var(RowDimmedTextColor)),
		),
	)

	cellStyle = style.New(
		style.PaddingXY(style.Px(8), style.Px(4)),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.BackgroundColor(style.Var(cellColor)),

		style.When(
			style.Attribute(alignAttribute, "right"),
			style.TextAlign(style.TextAlignRight),
		),
		style.When(
			style.Attribute(alignAttribute, "center"),
			style.TextAlign(style.TextAlignCenter),
		),
		style.When(
			style.First,
			style.BorderTopLeftRadius(style.Var(cellCorner)),
			style.BorderBottomLeftRadius(style.Var(cellCorner)),
		),
		style.When(
			style.Last,
			style.BorderTopRightRadius(style.Var(cellCorner)),
			style.BorderBottomRightRadius(style.Var(cellCorner)),
		),
	)
)

// tableRowsLook draws the rows of HTML a program puts in a table, a tr and its tds, as the
// kit's own (rowStyle).
func tableRowsLook() []rule {
	well := selector.Class("kit-table")
	title := tableTitles()
	cell := selector.Tag("td")
	row := well.Descendant(selector.Tag(rowsName)).Child(selector.Tag("tr"))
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
			style.BackgroundColor(style.Var(RowStripeColor)),
		),
		typed(row.Hover(),
			style.BackgroundColor(style.Var(RowHoverColor)),
		),
		typed(selected.Child(cell),
			style.BackgroundColor(style.Var(RowSelectedColor)),
			style.Color(style.Var(RowSelectedTextColor)),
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
			style.Color(style.Var(RowDimmedTextColor)),
		),
	}
}

// tableTitlesLook draws the columns' titles and their sort arrows.
func tableTitlesLook() []rule {
	well := selector.Class("kit-table")
	title := tableTitles()
	ascending := well.Descendant(title.Attr(selector.Attr("aria-sort").Equals("ascending")))
	descending := well.Descendant(title.Attr(selector.Attr("aria-sort").Equals("descending")))

	return []rule{
		typed(ascending,
			style.Color(style.Var(LightTextColor)),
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
		typed(well.Descendant(title.Not(selector.Any().FirstChild())),
			style.BorderLeft(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
		),
		// The titles stay above the rows as they scroll, as the old ember/ui's do.
		typed(well.Descendant(selector.Tag(titlesName)).Descendant(title),
			style.Position(style.PositionSticky),
			style.Top(style.Px(0)),
			style.ZIndex(1),
			style.BackgroundColor(style.Hex("#1f1b18")),
		),
	}
}

// tableCells and tableTitles are what a Table is made of, and the cells of HTML a program
// puts in it.
func tableCells() selector.Selector {
	return selector.Any().Is(selector.Tag(cellName), selector.Tag("td"))
}

func tableTitles() selector.Selector {
	return selector.Any().Is(selector.Tag(titleName), selector.Tag("th"))
}
