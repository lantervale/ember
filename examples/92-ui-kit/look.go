package main

import (
	"slices"

	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The colours of the journals and letters the gallery shows.
const (
	gold  = "#e0a040"
	cream = "#f2e6c9"
	ink   = "#d8ceb4"
	dim   = "#9a9384"
	brass = "#8a7a5a"
	seam  = "#4a4f5c"
	slate = "#2b2f3a"
	night = "#1d2129"
)

// card is a slate box in a thin brass frame, its corners rounded.
func card() style.Group {
	frame := style.Border(style.Px(1), style.BorderSolid, style.Hex(brass))

	return slices.Concat(
		frame,
		style.BorderRadius(style.Px(8)),
		style.Padding(style.Px(12)),
		style.Group{style.BackgroundColor(style.Hex(slate))},
	)
}

// written is a card of text: a journal, a quest, a letter.
func written() style.Group {
	text := style.Group{
		style.Width(style.Px(380)),
		style.Color(style.Hex(ink)),
		style.FontSize(style.Px(13)),
		style.LineHeight(style.LineHeightOf(style.Px(18))),
	}

	return append(card(), text...)
}

// margins are the four margins of an element, in points.
func margins(top, right, bottom, left float64) style.Group {
	return style.Group{
		style.MarginTop(style.Px(top)),
		style.MarginRight(style.Px(right)),
		style.MarginBottom(style.Px(bottom)),
		style.MarginLeft(style.Px(left)),
	}
}

// sized is an element width by height points, with more of its own.
func sized(width, height float64, more ...style.Setting) ui.Arg {
	size := []style.Setting{
		style.Width(style.Px(width)),
		style.Height(style.Px(height)),
	}

	return ui.Styled(append(size, more...)...)
}

// wide is an element width points wide.
func wide(width float64) ui.Arg {
	return ui.Styled(style.Width(style.Px(width)))
}

// screen is the room of a panel that is a whole screen.
func screen() ui.Arg {
	return ui.Styled(
		style.Width(style.Px(380)),
		style.PaddingXY(style.Px(24), style.Px(20)),
	)
}

// inked is a text in the colour hex, at size points.
func inked(hex string, size float64) ui.Arg {
	return ui.Styled(
		style.Color(style.Hex(hex)),
		style.FontSize(style.Px(size)),
	)
}

// pageLook lays an element out on the kit's window colour, with room round it.
func pageLook() style.Stylesheet {
	body := style.Rule(
		selector.Tag("body"),
		style.BackgroundColor(style.Var(kit.WindowColor)),
		style.Padding(style.Px(16)),
	)

	rules := slices.Concat(
		[]style.Ruleset{body},
		contentsRules(),
		partRules(),
		letterRules(),
	)

	return style.Sheet("page", rules...)
}

// contentsRules are a journal's contents, their chapters numbered and a bar down the side.
func contentsRules() []style.Ruleset {
	title := selector.ID("contents").Descendant(selector.Tag("h4"))
	number := style.ContentOf(
		style.CounterText("chapter", style.ListUpperRoman),
		style.Text(". "),
	)
	pages := style.ContentOf(
		style.Text(" · "),
		style.AttributeText("data-pages"),
		style.Text(" pages"),
	)

	contents := style.Rule(
		selector.ID("contents"),
		written(),
		style.Position(style.PositionRelative),
		style.CounterReset(style.Count("chapter", 0)),
	)

	bar := style.Rule(
		selector.ID("contents").Before(),
		style.Content(style.ContentOf(style.Text(""))),
		style.Position(style.PositionAbsolute),
		style.Top(style.Px(0)),
		style.Right(style.Px(0)),
		style.Width(style.Px(6)),
		style.Height(style.Percent(100)),
		style.BackgroundColor(style.Hex(gold)),
		style.BorderTopRightRadius(style.Px(8)),
		style.BorderBottomRightRadius(style.Px(8)),
	)

	chapter := style.Rule(
		title,
		margins(0, 0, 4, 0),
		style.FontSize(style.Px(14)),
		style.Color(style.Hex(cream)),
		style.CounterIncrement(style.Count("chapter", 1)),
	)

	chapterNumber := style.Rule(
		title.Before(),
		style.Content(number),
		style.Color(style.Hex(gold)),
	)

	chapterPages := style.Rule(
		title.Attr(selector.Attr("data-pages")).After(),
		style.Content(pages),
		style.FontWeight(style.WeightNormal),
		style.Color(style.Hex(brass)),
	)

	quote := style.Rule(
		selector.ID("contents").Descendant(selector.Tag("q")),
		style.Color(style.Hex(cream)),
		style.Quotes("«", "»"),
	)

	return []style.Ruleset{
		contents,
		bar,
		chapter,
		chapterNumber,
		chapterPages,
		quote,
	}
}

// partRules are the parts of each chapter, numbered under it, and the notes, with a marker
// of their own.
func partRules() []style.Ruleset {
	line := selector.ID("contents").Descendant(selector.Tag("li"))
	notesList := selector.ID("contents").Descendant(selector.Tag("ul"))
	note := notesList.Descendant(selector.Tag("li"))
	number := style.ContentOf(
		style.CounterText("chapter", style.ListDecimal),
		style.Text("."),
		style.CounterText("part", style.ListDecimal),
		style.Text(" "),
	)

	parts := style.Rule(
		selector.ID("contents").Descendant(selector.Tag("ol")),
		margins(0, 0, 8, 0),
		style.PaddingLeft(style.Px(28)),
		style.CounterReset(style.Count("part", 0)),
		style.ListStyleType(style.ListNone),
	)

	part := style.Rule(
		line,
		style.CounterIncrement(style.Count("part", 1)),
	)

	partNumber := style.Rule(
		line.Before(),
		style.Content(number),
		style.Color(style.Hex(brass)),
	)

	notes := style.Rule(
		notesList,
		style.Margin(style.Px(0)),
		style.PaddingLeft(style.Px(28)),
	)

	noteNumber := style.Rule(
		note.Before(),
		style.Content(style.NoContent),
	)

	noteMarker := style.Rule(
		note.Marker(),
		style.Content(style.ContentOf(style.Text("+ "))),
		style.Color(style.Hex(gold)),
	)

	return []style.Ruleset{
		parts,
		part,
		partNumber,
		notes,
		noteNumber,
		noteMarker,
	}
}

// letterRules are a letter whose text is selected and copied, its password whole or not at
// all and its seal never.
func letterRules() []style.Ruleset {
	letter := style.Rule(
		selector.ID("letter"),
		written(),
		style.UserSelect(style.UserSelectText),
	)

	selected := style.Rule(
		selector.ID("letter").Descendant(selector.Any()).Selection(),
		style.BackgroundColor(style.Hex(gold)),
		style.Color(style.Hex(night)),
	)

	paragraph := style.Rule(
		selector.ID("letter").Descendant(selector.Tag("p")),
		margins(0, 0, 8, 0),
	)

	password := style.Rule(
		selector.ID("letter").Descendant(selector.Tag("code")),
		style.UserSelect(style.UserSelectAll),
		style.Color(style.Hex(cream)),
		style.FontSize(style.Px(12)),
	)

	seal := style.Rule(
		selector.ID("letter").Descendant(selector.Class("seal")),
		style.Margin(style.Px(0)),
		style.UserSelect(style.UserSelectNone),
		style.Color(style.Hex(brass)),
	)

	return []style.Ruleset{
		letter,
		selected,
		paragraph,
		password,
		seal,
	}
}
