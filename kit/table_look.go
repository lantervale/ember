package kit

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The style of a table: a dark rounded well, and the grid in it.
//
//nolint:gochecknoglobals // made once, shared by every table
var (
	tableStyle = style.New(
		darkBarsStyle,
		style.Overflow(style.OverflowAuto),
		style.BackgroundColor(style.Var(WellColor)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
		style.BorderRadius(style.Px(6)),
		style.Color(style.Var(LightTextColor)),
		style.FontSize(style.Px(13)),
		style.TextShadow(style.NoShadow),
	)

	tableGridStyle = style.New(
		style.Width(style.Percent(100)),
		style.BorderSpacing(style.Px(0)),

		style.When(
			style.FocusShown,
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-2)),
		),
	)
)

// tableLook draws what is in a table, the kit's own parts and the HTML a program puts there
// alike: muted 11px titles, 13px rows striped faintly, the selected one an amber band. These
// rules weigh nothing, so any rule of a program wins over them, but for the one of NoHeader,
// which hides the titles whatever they are given.
func tableLook() []rule {
	return slices.Concat(
		tableBoxLook(),
		tableRowsLook(),
		tableTitlesLook(),
	)
}

// tableBoxLook draws the caption, the footer and the titles.
func tableBoxLook() []rule {
	either := selector.Any()
	well := selector.Class("kit-table")
	caption := selector.Tag("caption")
	title := tableTitles()
	footer := well.Descendant(selector.Tag("tfoot"))

	return []rule{
		typed(well.Class("kit-no-header").Descendant(selector.Tag(titlesName)),
			style.Display(style.DisplayNone),
		),
		// A caption over the titles, or under the rows with Below, ruled off; a footer's rows ruled
		// off under the body, muted.
		typed(either.Where(well.Descendant(caption)),
			style.PaddingXY(style.Px(8), style.Px(6)),
			style.BorderBottom(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
			style.FontSize(style.Px(12)),
			style.TextAlign(style.TextAlignStart),
		),
		typed(either.Where(well.Descendant(caption.Class("kit-below"))),
			style.CaptionSide(style.CaptionBottom),
			style.BorderBottom(style.BorderMedium, style.BorderNone, style.CurrentColor),
			style.BorderTop(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
		),
		typed(either.Where(footer),
			style.Set(RowStripeColor, style.RGBA(0, 0, 0, 0)),
			style.Set(RowHoverColor, style.RGBA(0, 0, 0, 0)),
		),
		typed(either.Where(footer.Descendant(tableCells())),
			style.BorderTop(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
			style.Color(style.Var(MutedColor)),
		),
		typed(either.Where(well.Descendant(title)),
			style.PaddingXY(style.Px(8), style.Px(5)),
			style.Color(style.Var(MutedColor)),
			style.FontSize(style.Px(11)),
			style.FontWeight(style.WeightNormal),
			style.TextAlign(style.TextAlignLeft),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
	}
}

// tableRowsLook draws the rows of HTML a program puts in a table, a tr and its tds, as the
// kit's own (rowStyle, cellStyle), and aligns the cells of both.
func tableRowsLook() []rule {
	either := selector.Any()
	well := selector.Class("kit-table")
	title := tableTitles()
	cell := tableCells()
	td := selector.Tag("td")
	body := well.Descendant(selector.Tag(rowsName))
	tr := body.Child(selector.Tag("tr"))
	row := body.Child(tableRows())
	selected := row.Attr(selector.Attr("aria-selected").Equals("true"))

	return []rule{
		typed(either.Where(well.Descendant(td)),
			style.PaddingXY(style.Px(8), style.Px(4)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
		typed(either.Where(well.Descendant(title.Class("kit-right"))),
			style.TextAlign(style.TextAlignRight),
		).also(either.Where(well.Descendant(cell.Class("kit-right")))),
		typed(either.Where(well.Descendant(title.Class("kit-center"))),
			style.TextAlign(style.TextAlignCenter),
		).also(either.Where(well.Descendant(cell.Class("kit-center")))),
		typed(either.Where(tr.NthChild(2, 0)),
			style.BackgroundColor(style.Var(RowStripeColor)),
		),
		typed(either.Where(tr.Hover()),
			style.BackgroundColor(style.Var(RowHoverColor)),
		),
		typed(either.Where(selected.Child(td)),
			style.BackgroundColor(style.Var(RowSelectedColor)),
			style.Color(style.Var(RowSelectedTextColor)),
		),
		typed(either.Where(selected.Child(td.FirstChild())),
			style.BorderTopLeftRadius(style.Px(4)),
			style.BorderBottomLeftRadius(style.Px(4)),
		),
		typed(either.Where(selected.Child(td.LastChild())),
			style.BorderTopRightRadius(style.Px(4)),
			style.BorderBottomRightRadius(style.Px(4)),
		),
		typed(either.Where(row.Attr(selector.Attr("aria-disabled").Equals("true")).Child(td)),
			style.Color(style.Var(RowDimmedTextColor)),
		),
	}
}

// tableTitlesLook draws the columns' titles and their sort arrows.
func tableTitlesLook() []rule {
	either := selector.Any()
	well := selector.Class("kit-table")
	title := tableTitles()
	ascending := well.Descendant(title.Attr(selector.Attr("aria-sort").Equals("ascending")))
	descending := well.Descendant(title.Attr(selector.Attr("aria-sort").Equals("descending")))

	return []rule{
		typed(either.Where(ascending),
			style.Color(style.Var(LightTextColor)),
		).also(either.Where(descending)),
		// The sort arrow, the old ember/ui's 8×4 triangle at the title's right, drawn from a 2x
		// picture; the title keeps clear of it.
		typed(either.Where(well.Descendant(title.Attr(selector.Attr("aria-sort")))),
			style.PaddingRight(style.Px(22)),
		),
		typed(either.Where(ascending),
			style.BackgroundRepeat(style.NoRepeat),
			style.BackgroundSize(style.SizeOf(style.Px(8), style.Px(4))),
			style.BackgroundPosition(style.FromEnd(style.Px(10)), style.Centered),
		).also(either.Where(descending)),
		typed(either.Where(ascending),
			style.BackgroundImage(style.Picture("images/sort-up.png")),
		),
		typed(either.Where(descending),
			style.BackgroundImage(style.Picture("images/sort-down.png")),
		),
		// The focus ring stands inside the title: the well would cut it off outside.
		typed(either.Where(well.Descendant(title.FocusVisible())),
			style.OutlineOffset(style.Px(-2)),
		),
		// The old ember/ui's 1px separators between the titles.
		typed(either.Where(well.Descendant(title.Not(selector.Any().FirstChild()))),
			style.BorderLeft(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
		),
		// The titles stay above the rows as they scroll, as the old ember/ui's do.
		typed(either.Where(well.Descendant(selector.Tag(titlesName)).Descendant(title)),
			style.Position(style.PositionSticky),
			style.Top(style.Px(0)),
			style.ZIndex(1),
			style.BackgroundColor(style.Var(WellColor)),
		),
	}
}

// tableRows, tableCells and tableTitles are what a Table is made of, and the rows of HTML a
// program puts in it.
func tableRows() selector.Selector {
	return selector.Any().Is(selector.Tag(rowName), selector.Tag("tr"))
}

func tableCells() selector.Selector {
	return selector.Any().Is(selector.Tag(cellName), selector.Tag("td"))
}

func tableTitles() selector.Selector {
	return selector.Any().Is(selector.Tag(titleName), selector.Tag("th"))
}
