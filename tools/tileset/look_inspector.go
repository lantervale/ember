package main

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The inspector's colours.
const (
	parchment = "#f1e9d7"
	quiet     = "#b8b0a6"
	brass     = "#ac9672"
	amber     = "#ffcf76"
	bark      = "#3f362e"
)

// inspectorLook is the look of the tile inspector, all of it inside #inspector.
func inspectorLook() style.Stylesheet {
	rules := slices.Concat(
		inspectorRules(),
		inspectorTextRules(),
		inspectorFieldRules(),
		foldRules(),
		objectRules(),
		inspectorButtonRules(),
	)

	return style.Sheet("inspector", rules...)
}

// inspected is what is inside the inspector.
func inspected(inside selector.Selector) selector.Selector {
	return selector.ID("inspector").Descendant(inside)
}

// nameAndValue are the inspector's two columns: the names' own width, the values
// taking the rest, however long they are.
func nameAndValue() style.TrackList {
	return style.Tracks(
		style.TrackOf(style.Px(120)),
		style.MinMax(style.Px(0), style.Fr(1)),
	)
}

// inspectorRules are the grid of names and values, and the rows across it.
func inspectorRules() []style.Ruleset {
	table := style.Rule(
		selector.ID("inspector"),
		style.Display(style.DisplayGrid),
		style.GridTemplateColumns(nameAndValue()),
		style.RowGap(style.Px(6)),
		style.ColumnGap(style.Px(12)),
		style.AlignItems(style.AlignCenter),
		style.FontSize(style.Px(15)),
		style.Color(style.Hex(parchment)),
	)

	parts := style.Rule(
		inspected(selector.ID("properties")),
		style.Display(style.DisplayContents),
	).Also(inspected(selector.ID("objects")))

	full := style.Rule(
		inspected(selector.Class("full")),
		style.GridColumn(style.Line(1), style.Line(-1)),
	)

	gone := style.Rule(
		inspected(selector.Class("hidden")),
		style.Display(style.DisplayNone),
	)

	row := style.Rule(
		inspected(selector.Class("row")),
		style.Display(style.DisplayFlex),
		style.Gap(style.Px(8)),
		style.AlignItems(style.AlignCenter),
		style.MinWidth(style.Px(0)),
	)

	pair := style.Rule(
		inspected(selector.Class("pair")),
		style.Display(style.DisplayFlex),
		style.Gap(style.Px(6)),
		style.MinWidth(style.Px(0)),
	)

	half := style.Rule(
		inspected(selector.Class("pair").Child(selector.Tag("input"))),
		style.Flex(1, 1, style.Px(0)),
		style.MinWidth(style.Px(0)),
	)

	return []style.Ruleset{
		table,
		parts,
		full,
		gone,
		row,
		pair,
		half,
	}
}

// inspectorTextRules are the headings, the captions and the hints.
func inspectorTextRules() []style.Ruleset {
	heading := style.Rule(
		inspected(selector.Class("head")),
		style.FontSize(style.Px(11)),
		style.LetterSpacing(style.Px(1)),
		style.Color(style.Hex(quiet)),
	)

	group := style.Rule(
		inspected(selector.Class("group")),
		style.PaddingTop(style.Px(4)),
		style.FontSize(style.Px(12)),
		style.FontWeight(style.WeightBold),
		style.Color(style.Hex(quiet)),
	)

	caption := style.Rule(
		inspected(selector.Class("caption")),
		style.PaddingLeft(style.Px(12)),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
	)

	subCaption := style.Rule(
		inspected(selector.Class("caption").Class("sub")),
		style.PaddingLeft(style.Px(24)),
	)

	hint := style.Rule(
		inspected(selector.Class("hint")),
		style.FontSize(style.Px(13)),
		style.Color(style.Hex(quiet)),
		style.MinWidth(style.Px(0)),
		style.OverflowWrap(style.OverflowWrapAnywhere),
	)

	lines := style.Rule(
		inspected(selector.Class("lines")),
		style.WhiteSpace(style.WhiteSpacePreLine),
	)

	return []style.Ruleset{
		heading,
		group,
		caption,
		subCaption,
		hint,
		lines,
	}
}

// inspectorFieldRules are the fields, one an unset property keeps faded.
func inspectorFieldRules() []style.Ruleset {
	checkbox := selector.Attr("type").Equals("checkbox")
	text := selector.Tag("input").Not(selector.Any().Attr(checkbox))

	field := style.Rule(
		inspected(text),
		style.Width(style.Percent(100)),
		style.MinWidth(style.Px(0)),
		style.Height(style.Px(26)),
		style.PaddingXY(style.Px(6), style.Px(3)),
		style.BackgroundColor(style.Hex("#2a251f")),
		style.Border(style.Px(1), style.BorderSolid, style.Hex(brass)),
		style.BorderRadius(style.Px(4)),
	).Also(inspected(selector.Tag("select")))

	choice := style.Rule(
		inspected(selector.Tag("select")),
		style.BackgroundColor(style.Hex(bark)),
	)

	box := style.Rule(
		inspected(selector.Tag("input").Attr(checkbox)),
		style.Flex(0, 0, style.Auto),
	)

	focused := style.Rule(
		inspected(selector.Tag("input").FocusVisible()),
		style.Outline(style.Px(2), style.OutlineSolid, style.Hex(amber)),
	).Also(
		inspected(selector.Tag("select").FocusVisible()),
		inspected(selector.Tag("button").FocusVisible()),
		inspected(selector.Class("fold").FocusVisible()),
	)

	fixed := style.Rule(
		inspected(selector.Tag("input").Attr(selector.Attr("readonly"))),
		style.Color(style.Hex(quiet)),
	)

	unset := style.Rule(
		inspected(selector.Class("unset")),
		style.Opacity(0.5),
	)

	return []style.Ruleset{
		field,
		choice,
		box,
		focused,
		fixed,
		unset,
	}
}

// foldRules are the object rows that fold, a summary of each in one line.
func foldRules() []style.Ruleset {
	fold := style.Rule(
		inspected(selector.Class("fold")),
		style.Padding(style.Px(2)),
		style.BorderRadius(style.Px(4)),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.Cursor(style.CursorPointer),
	)

	lit := style.Rule(
		inspected(selector.Class("fold").Hover()),
		style.BackgroundColor(style.RGBA(255, 255, 255, 0.06)),
	)

	summary := style.Rule(
		inspected(selector.Class("summary")),
		style.MinWidth(style.Px(0)),
		style.Overflow(style.OverflowHidden),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.TextOverflow(style.TextOverflowEllipsis),
		style.FontSize(style.Px(13)),
		style.Color(style.Hex(quiet)),
	)

	title := style.Rule(
		inspected(selector.Class("object-title")),
		style.PaddingLeft(style.Px(12)),
		style.FontWeight(style.WeightBold),
	)

	return []style.Ruleset{
		fold,
		lit,
		summary,
		title,
	}
}

// objectRules are the band round the selected object, and the actions under the objects.
func objectRules() []style.Ruleset {
	band := style.Rule(
		inspected(selector.Class("band")),
		style.GridColumn(style.Line(1), style.Line(-1)),
		style.Display(style.DisplayGrid),
		style.GridTemplateColumns(nameAndValue()),
		style.RowGap(style.Px(6)),
		style.ColumnGap(style.Px(12)),
		style.AlignItems(style.AlignCenter),
		style.MarginXY(style.Px(-8), style.Px(0)),
		style.PaddingXY(style.Px(8), style.Px(6)),
		style.BorderRadius(style.Px(6)),
		style.BackgroundColor(style.Hex("#3a2c20")),
	)

	actions := style.Rule(
		inspected(selector.Class("actions")),
		style.GridColumn(style.Line(1), style.Line(-1)),
		style.Display(style.DisplayFlex),
		style.Gap(style.Px(8)),
		style.AlignItems(style.AlignCenter),
		style.MinWidth(style.Px(0)),
	)

	spacer := style.Rule(
		inspected(selector.Class("actions").Descendant(selector.Class("spacer"))),
		style.Flex(1, 1, style.Px(0)),
	)

	add := style.Rule(
		inspected(selector.ID("add-object")),
		style.Width(style.Px(140)),
		style.Flex(0, 0, style.Auto),
	)

	return []style.Ruleset{
		band,
		actions,
		spacer,
		add,
	}
}

// inspectorButtonRules are the buttons, the one that deletes in red.
func inspectorButtonRules() []style.Ruleset {
	button := style.Rule(
		inspected(selector.Tag("button")),
		style.Height(style.Px(26)),
		style.PaddingXY(style.Px(10), style.Px(0)),
		style.Border(style.Px(1), style.BorderSolid, style.Hex(brass)),
		style.BorderRadius(style.Px(4)),
		style.BackgroundColor(style.Hex("#2d2d2e")),
		style.Color(style.Hex(parchment)),
		style.Flex(0, 0, style.Auto),
	)

	lit := style.Rule(
		inspected(selector.Tag("button").Hover()),
		style.BackgroundColor(style.Hex(bark)),
		style.Color(style.Hex(amber)),
	)

	disabled := style.Rule(
		inspected(selector.Tag("button").Disabled()),
		style.Opacity(0.5),
	)

	remove := style.Rule(
		inspected(selector.ID("delete")),
		noBorder(),
		style.BackgroundColor(style.Hex("#8a3129")),
		style.Color(style.Hex("#f6e6dc")),
	)

	removeLit := style.Rule(
		inspected(selector.ID("delete").Hover()),
		style.BackgroundColor(style.Hex("#a03a30")),
		style.Color(style.Hex("#ffffff")),
	)

	return []style.Ruleset{
		button,
		lit,
		disabled,
		remove,
		removeLit,
	}
}
