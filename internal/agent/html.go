package agent

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// rootColour is the text's colour, by the scheme the page is in.
func rootColour() []rule {
	return []rule{
		given(selector.Tag("html"),
			style.Color(system("canvastext")),
		),
	}
}

// boxes are the elements that stand on lines of their own, and those hidden.
func boxes() []rule {
	return []rule{
		givenEach(
			tags(
				"html", "body", "div", "section", "header", "footer", "nav", "main", "aside", "article", "p",
				"h1", "h2", "h3", "h4", "details", "summary", "dialog", "hr", "pre", "ul", "ol", "menu", "dl",
				"dt", "dd", "h5", "h6", "blockquote", "figure", "figcaption", "form", "address", "hgroup",
				"search", "center", "fieldset", "legend",
			),
			style.Display(style.DisplayBlock),
		),
		given(selector.Tag("li"),
			style.Display(style.DisplayListItem),
		),
		givenEach(subjects(selector.Tag("li").Marker(), selector.Tag("summary").Marker()),
			unicodeBidi(computed.BidiIsolate),
			tabularFigures(),
			textAsWritten(),
		),
		given(selector.Any().Attr(selector.Attr("hidden")),
			style.Display(style.DisplayNone),
		),
	}
}

// directions are the elements whose text runs in a direction of its own.
func directions() []rule {
	return []rule{
		givenEach(
			subjects(
				selector.Any().Attr(selector.Attr("dir")).Dir(selector.LTR),
				selector.Tag("bdi").Dir(selector.LTR),
				selector.Tag("input").Attr(selector.Attr("type").Equals("tel").CaseInsensitive()).Dir(selector.LTR),
			),
			direction(computed.LTR),
		),
		givenEach(
			subjects(
				selector.Any().Attr(selector.Attr("dir")).Dir(selector.RTL),
				selector.Tag("bdi").Dir(selector.RTL),
			),
			direction(computed.RTL),
		),
		givenEach(
			subjects(
				selector.Tag("address"),
				selector.Tag("blockquote"),
				selector.Tag("center"),
				selector.Tag("div"),
				selector.Tag("figure"),
				selector.Tag("figcaption"),
				selector.Tag("footer"),
				selector.Tag("form"),
				selector.Tag("header"),
				selector.Tag("hr"),
				selector.Tag("legend"),
				selector.Tag("main"),
				selector.Tag("p"),
				selector.Tag("pre"),
				selector.Tag("search"),
				selector.Tag("article"),
				selector.Tag("aside"),
				selector.Tag("nav"),
				selector.Tag("section"),
				selector.Tag("hgroup"),
				selector.Tag("h1"),
				selector.Tag("h2"),
				selector.Tag("h3"),
				selector.Tag("h4"),
				selector.Tag("h5"),
				selector.Tag("h6"),
				selector.Tag("summary"),
				selector.Tag("ul"),
				selector.Tag("ol"),
				selector.Tag("menu"),
				selector.Tag("li"),
				selector.Tag("dl"),
				selector.Tag("dt"),
				selector.Tag("dd"),
				selector.Tag("table"),
				selector.Tag("caption"),
				selector.Tag("colgroup"),
				selector.Tag("col"),
				selector.Tag("thead"),
				selector.Tag("tbody"),
				selector.Tag("tfoot"),
				selector.Tag("tr"),
				selector.Tag("td"),
				selector.Tag("th"),
				selector.Any().Attr(selector.Attr("dir")),
				selector.Tag("bdi"),
			),
			unicodeBidi(computed.BidiIsolate),
		),
		givenEach(subjects(selector.Tag("bdo"), selector.Tag("bdo").Attr(selector.Attr("dir"))),
			unicodeBidi(computed.BidiIsolateOverride),
		),
		givenEach(
			subjects(
				selector.Tag("textarea").Attr(selector.Attr("dir").Equals("auto").CaseInsensitive()),
				selector.Tag("pre").Attr(selector.Attr("dir").Equals("auto").CaseInsensitive()),
			),
			unicodeBidi(computed.BidiPlaintext),
		),
	}
}

// tableBoxes are the parts of a table, and the input that has no box.
func tableBoxes() []rule {
	return []rule{
		given(selector.Tag("input").Attr(selector.Attr("type").Equals("hidden").CaseInsensitive()),
			rules.Important(style.Display(style.DisplayNone)),
		),
		given(selector.Tag("table"),
			style.Display(style.DisplayTable),
			style.BorderSpacing(style.Px(2)),
		),
		given(selector.Tag("thead"),
			style.Display(style.DisplayTableHeaderGroup),
		),
		given(selector.Tag("tbody"),
			style.Display(style.DisplayTableRowGroup),
		),
		given(selector.Tag("tfoot"),
			style.Display(style.DisplayTableFooterGroup),
		),
		given(selector.Tag("tr"),
			style.Display(style.DisplayTableRow),
		),
		givenEach(tags("td", "th"),
			style.Display(style.DisplayTableCell),
		),
		given(selector.Tag("caption"),
			style.Display(style.DisplayTableCaption),
		),
		given(selector.Tag("col"),
			style.Display(displayPart(computed.TableColumn)),
		),
		given(selector.Tag("colgroup"),
			style.Display(displayPart(computed.TableColumnGroup)),
		),
		given(selector.Tag("caption"),
			style.TextAlign(style.TextAlignCenter),
		),
	}
}

// margins are those round the page, its paragraphs and its headings.
func margins() []rule {
	return []rule{
		given(selector.Tag("body"),
			style.Margin(style.Px(8)),
		),
		given(selector.Tag("p"),
			marginBlock(style.Em(1)),
			marginInline(style.Px(0)),
		),
		given(selector.Tag("h1"),
			marginBlock(style.Em(0.67)),
			marginInline(style.Px(0)),
		),
		given(selector.Tag("h2"),
			marginBlock(style.Em(0.83)),
			marginInline(style.Px(0)),
		),
		given(selector.Tag("h3"),
			marginBlock(style.Em(1)),
			marginInline(style.Px(0)),
		),
		given(selector.Tag("h4"),
			marginBlock(style.Em(1.33)),
			marginInline(style.Px(0)),
		),
		given(selector.Tag("h5"),
			marginBlock(style.Em(1.67)),
			marginInline(style.Px(0)),
		),
		given(selector.Tag("h6"),
			marginBlock(style.Em(2.33)),
			marginInline(style.Px(0)),
		),
	}
}

// listMarks are the marks and the margins of lists, by how deep each stands.
func listMarks() []rule {
	return []rule{
		givenEach(tags("ul", "ol", "menu"),
			marginBlock(style.Em(1)),
			marginInline(style.Px(0)),
			paddingInlineStart(style.Px(40)),
		),
		givenEach(tags("ul", "menu"),
			style.ListStyleType(style.ListDisc),
		),
		given(selector.Tag("ol"),
			style.ListStyleType(style.ListDecimal),
		),
		givenEach(lists(2, "ul", "menu"),
			style.ListStyleType(style.ListCircle),
		),
		givenEach(lists(3, "ul", "menu"),
			style.ListStyleType(style.ListSquare),
		),
		givenEach(lists(2, "ul", "ol", "menu"),
			marginBlock(style.Px(0)),
		),
		given(selector.Tag("dl"),
			marginBlock(style.Em(1)),
			marginInline(style.Px(0)),
		),
		given(selector.Tag("dd"),
			marginInlineStart(style.Px(40)),
		),
	}
}

// quotesAndLines are the quotes and figures set in from the text, and the line
// between two parts of it.
func quotesAndLines() []rule {
	return []rule{
		givenEach(tags("blockquote", "figure"),
			marginBlock(style.Em(1)),
			marginInline(style.Px(40)),
		),
		given(selector.Tag("hr"),
			marginBlock(style.Em(0.5)),
			marginInline(style.Auto),
			style.Border(style.Px(1), style.BorderInset, gray),
			style.Color(gray),
			style.Overflow(style.OverflowHidden),
		),
	}
}

// headings are the size of each heading.
func headings() []rule {
	return []rule{
		given(selector.Tag("h1"),
			style.FontSize(style.Em(2)),
		),
		given(selector.Tag("h2"),
			style.FontSize(style.Em(1.5)),
		),
		given(selector.Tag("h3"),
			style.FontSize(style.Em(1.17)),
		),
		given(selector.Tag("h4"),
			style.FontSize(style.Em(1)),
		),
		given(selector.Tag("h5"),
			style.FontSize(style.Em(0.83)),
		),
		given(selector.Tag("h6"),
			style.FontSize(style.Em(0.67)),
		),
	}
}

// phrases are how words are told apart, in text and in the cells of a table.
func phrases() []rule {
	return []rule{
		givenEach(tags("h1", "h2", "h3", "h4", "h5", "h6", "th", "strong", "b"),
			style.FontWeight(style.WeightBold),
		),
		givenEach(tags("td", "th"),
			style.Padding(style.Px(1)),
		),
		given(selector.Tag("th"),
			style.TextAlign(style.TextAlignCenter),
		),
		givenEach(tags("em", "i", "cite", "var", "dfn", "address"),
			style.FontStyle(style.FontStyleItalic),
		),
		givenEach(tags("small", "sub", "sup"),
			style.FontSize(style.FontSizeSmaller),
		),
		givenEach(
			subjects(
				selector.Tag("thead"),
				selector.Tag("tbody"),
				selector.Tag("tfoot"),
				selector.Tag("table").Child(selector.Tag("tr")),
			),
			style.VerticalAlign(style.VerticalMiddle),
		),
		givenEach(tags("thead", "tbody", "tfoot", "tr"),
			style.BorderTopColor(style.Inherit),
			style.BorderRightColor(style.Inherit),
			style.BorderBottomColor(style.Inherit),
			style.BorderLeftColor(style.Inherit),
		),
		givenEach(tags("tr", "td", "th"),
			style.VerticalAlign(style.Inherit),
		),
		given(selector.Tag("sub"),
			style.VerticalAlign(style.VerticalSub),
		),
		given(selector.Tag("sup"),
			style.VerticalAlign(style.VerticalSuper),
		),
		given(selector.Tag("q").Before(),
			quoteMark(style.OpenQuote),
		),
		given(selector.Tag("q").After(),
			quoteMark(style.CloseQuote),
		),
		given(selector.Tag("big"),
			style.FontSize(style.FontSizeLarger),
		),
		given(selector.Tag("center"),
			style.TextAlign(computed.BlockCenter),
		),
	}
}

// oldElements are those pages still write that ember has no tag for. A marquee stands
// still: its text wraps in its box.
func oldElements() []rule {
	return []rule{
		given(selector.Tag("nobr"),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
		given(selector.Tag("wbr").Before(),
			style.Content(style.ContentOf(style.Text(zeroWidthSpace))),
			style.WhiteSpace(style.WhiteSpaceNormal),
		),
		given(selector.Tag("marquee"),
			style.Display(style.DisplayInlineBlock),
			style.TextAlign(style.Initial),
		),
		given(selector.Tag("strike"),
			textDecoration(computed.LineThrough, computed.DecorationSolid),
		),
	}
}

// zeroWidthSpace is the character a line may break at.
const zeroWidthSpace = "\u200b"

// groupsOfFields are a fieldset and its legend.
func groupsOfFields() []rule {
	return []rule{
		given(selector.Tag("fieldset"),
			marginInline(style.Px(2)),
			paddingBlock(style.Em(0.35), style.Em(0.625)),
			paddingInline(style.Em(0.75)),
			style.Border(style.Px(2), style.BorderGroove, system("threedface")),
			style.MinWidth(style.MinContent),
		),
		given(selector.Tag("fieldset"),
			style.Display(style.DisplayFlowRoot),
		),
		given(selector.Tag("fieldset").Child(selector.Tag("legend")),
			style.Width(style.FitContent),
		),
		given(selector.Tag("legend"),
			paddingInline(style.Px(2)),
		),
	}
}

// annotations are what is marked, and what stands over the text it explains.
func annotations() []rule {
	return []rule{
		given(selector.Tag("mark"),
			style.BackgroundColor(system("mark")),
			style.Color(system("marktext")),
		),
		given(selector.Tag("ruby"),
			style.Display(displayRuby),
			textIndent(style.Px(0)),
		),
		given(selector.Tag("rt"),
			lineHeight(values.LineHeight{}),
			textIndent(style.Px(0)),
			noEmphasis(),
		),
		given(selector.Tag("ruby").Child(selector.Tag("rt")),
			style.Display(displayRubyText),
			style.FontSize(style.Percent(50)),
			style.TextAlign(style.TextAlignStart),
		),
		given(selector.Tag("rp"),
			style.Display(style.DisplayNone),
		),
	}
}

// links are what leads elsewhere, and the lines under or through words. A link is of its own blue and red on
// every system, as in Chrome, where LinkText and ActiveText are Windows' on Windows.
func links() []rule {
	link := selector.Tag("a").Link()

	return []rule{
		given(link,
			style.Color(lightDark(style.Hex("#0000ee"), style.Hex("#9e9eff"))),
			style.Cursor(style.CursorPointer),
			textDecoration(computed.Underline, computed.DecorationSolid),
		),
		givenEach(tags("u", "ins"),
			textDecoration(computed.Underline, computed.DecorationSolid),
		),
		givenEach(tags("s", "del"),
			textDecoration(computed.LineThrough, computed.DecorationSolid),
		),
		given(selector.Tag("abbr").Attr(selector.Attr("title")),
			textDecoration(computed.Underline, computed.DecorationDotted),
		),
		given(link.Active(),
			style.Color(lightDark(style.Hex("#ff0000"), style.Hex("#ff9e9e"))),
		),
	}
}

// preformatted text keeps its spaces and its lines.
func preformatted() []rule {
	return []rule{
		given(selector.Tag("pre"),
			marginBlock(style.Em(1)),
			marginInline(style.Px(0)),
			style.WhiteSpace(style.WhiteSpacePre),
		),
	}
}

// embedded are the elements that stand in a line as one box.
func embedded() []rule {
	iframe := selector.Tag("iframe")

	return []rule{
		givenEach(
			subjects(
				selector.Tag("button"),
				selector.Tag("input"),
				selector.Tag("select"),
				selector.Tag("textarea"),
				selector.Tag("progress"),
				selector.Tag("meter"),
				selector.Tag("img"),
				selector.Tag("canvas"),
				selector.Tag("svg"),
				iframe,
			),
			style.Display(style.DisplayInlineBlock),
		),
		given(iframe,
			style.Border(style.Px(2), style.BorderInset, style.Hex("#eeeeee")),
		),
		givenEach(
			subjects(
				iframe.Attr(selector.Attr("frameborder").Equals("0")),
				iframe.Attr(selector.Attr("frameborder").Equals("no").CaseInsensitive()),
			),
			style.BorderWidth(style.Px(0)),
		),
	}
}

// disclosures are a details and the summary that opens it.
func disclosures() []rule {
	details := selector.Tag("details")
	summary := selector.Tag("summary")

	return []rule{
		given(summary,
			style.Display(style.DisplayListItem),
		),
		given(details.Child(summary),
			style.ListStyleType(style.ListStyle{Style: computed.ListDisclosureClosed}),
		),
		given(details.Attr(selector.Attr("open")).Child(summary),
			style.ListStyleType(style.ListStyle{Style: computed.ListDisclosureOpen}),
		),
		given(details.Open().Child(summary),
			style.ListStyleType(style.ListStyle{Style: computed.ListDisclosureOpen}),
		),
	}
}

// overlays are what stands over the page: a dialog, a popover, and what is
// behind them.
func overlays() []rule {
	dialog := selector.Tag("dialog")
	popover := selector.Any().Attr(selector.Attr("popover"))

	return []rule{
		given(dialog,
			style.Position(style.PositionAbsolute),
			style.Left(style.Px(0)),
			style.Right(style.Px(0)),
			style.Margin(style.Auto),
			style.Width(style.FitContent),
			style.Height(style.FitContent),
			style.Padding(style.Em(1)),
			style.Border(style.BorderMedium, style.BorderSolid, style.CurrentColor),
			style.BackgroundColor(system("canvas")),
			style.Color(system("canvastext")),
		),
		given(dialog.Modal(),
			style.Position(style.PositionFixed),
			style.Overflow(style.OverflowAuto),
			style.Top(style.Px(0)),
			style.Bottom(style.Px(0)),
			style.MaxWidth(withinTheView()),
			style.MaxHeight(withinTheView()),
		),
		given(selector.Any().Backdrop(),
			style.Display(style.DisplayBlock),
			style.Position(style.PositionFixed),
			style.Inset(style.Px(0)),
		),
		given(dialog.Backdrop(),
			style.BackgroundColor(style.RGBA(0, 0, 0, 0.1)),
		),
		given(selector.Any().PopoverOpen().Backdrop(),
			rules.Important(noPointer()),
			style.BackgroundColor(style.Transparent),
		),
		given(dialog.Not(selector.Any().Attr(selector.Attr("open"))),
			style.Display(style.DisplayNone),
		),
		given(popover,
			style.Position(style.PositionFixed),
			style.Inset(style.Px(0)),
			style.Width(style.FitContent),
			style.Height(style.FitContent),
			style.Margin(style.Auto),
			style.Border(style.BorderMedium, style.BorderSolid, style.CurrentColor),
			style.Padding(style.Em(0.25)),
			style.Overflow(style.OverflowAuto),
			style.Color(system("canvastext")),
			style.BackgroundColor(system("canvas")),
		),
		given(popover.Not(selector.Any().PopoverOpen()).Not(dialog.Attr(selector.Attr("open"))),
			style.Display(style.DisplayNone),
		),
		given(dialog.PopoverOpen(),
			style.Display(style.DisplayBlock),
		),
	}
}
