package agent

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// rootColour is the text's colour, by the scheme the page is in.
func rootColour() []rule {
	return []rule{
		on(selector.Tag("html"),
			"color: CanvasText",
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
			style.Display(displayTable),
			style.BorderSpacing(style.Px(2)),
		),
		given(selector.Tag("thead"),
			style.Display(displayPart(computed.TableHeaderGroup)),
		),
		given(selector.Tag("tbody"),
			style.Display(displayPart(computed.TableRowGroup)),
		),
		given(selector.Tag("tfoot"),
			style.Display(displayPart(computed.TableFooterGroup)),
		),
		given(selector.Tag("tr"),
			style.Display(displayPart(computed.TableRow)),
		),
		givenEach(tags("td", "th"),
			style.Display(displayPart(computed.TableCell)),
		),
		given(selector.Tag("caption"),
			style.Display(displayPart(computed.TableCaption)),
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
		onEach(tags("h1", "h2", "h3", "h4", "h5", "h6", "th", "strong", "b"),
			"font-weight: bold",
		),
		onEach(tags("td", "th"),
			"padding: 1px",
		),
		on(selector.Tag("th"),
			"text-align: center",
		),
		onEach(tags("em", "i", "cite", "var", "dfn", "address"),
			"font-style: italic",
		),
		onEach(tags("small", "sub", "sup"),
			"font-size: smaller",
		),
		onEach(
			subjects(
				selector.Tag("thead"),
				selector.Tag("tbody"),
				selector.Tag("tfoot"),
				selector.Tag("table").Child(selector.Tag("tr")),
			),
			"vertical-align: middle",
		),
		onEach(tags("thead", "tbody", "tfoot", "tr"),
			"border-top-color: inherit",
			"border-right-color: inherit",
			"border-bottom-color: inherit",
			"border-left-color: inherit",
		),
		onEach(tags("tr", "td", "th"),
			"vertical-align: inherit",
		),
		on(selector.Tag("sub"),
			"vertical-align: sub",
		),
		on(selector.Tag("sup"),
			"vertical-align: super",
		),
		on(selector.Tag("q").Before(),
			"content: open-quote",
		),
		on(selector.Tag("q").After(),
			"content: close-quote",
		),
		on(selector.Tag("big"),
			"font-size: larger",
		),
		on(selector.Tag("center"),
			"text-align: -webkit-center",
		),
	}
}

// groupsOfFields are a fieldset and its legend.
func groupsOfFields() []rule {
	return []rule{
		on(selector.Tag("fieldset"),
			"margin-inline: 2px",
			"padding-block: 0.35em 0.625em",
			"padding-inline: 0.75em",
			"border: 2px groove ThreeDFace",
			"min-width: min-content",
		),
		on(selector.Tag("fieldset"),
			"display: flow-root",
		),
		on(selector.Tag("fieldset").Child(selector.Tag("legend")),
			"width: fit-content",
		),
		on(selector.Tag("legend"),
			"padding-inline: 2px",
		),
	}
}

// annotations are what is marked, and what stands over the text it explains.
func annotations() []rule {
	return []rule{
		on(selector.Tag("mark"),
			"background-color: Mark",
			"color: MarkText",
		),
		on(selector.Tag("ruby"),
			"display: ruby",
		),
		onEach(tags("rt", "rtc"),
			"display: ruby-text",
			"font-size: 50%",
			"line-height: normal",
		),
		on(selector.Tag("rtc").Child(selector.Tag("rt")),
			"font-size: 100%",
		),
		on(selector.Tag("rp"),
			"display: none",
		),
	}
}

// links are what leads elsewhere, and the lines under or through words.
func links() []rule {
	link := selector.Tag("a").Link()

	return []rule{
		on(link,
			"color: LinkText",
			"cursor: pointer",
			"text-decoration: underline",
		),
		onEach(tags("u", "ins"),
			"text-decoration: underline",
		),
		onEach(tags("s", "del"),
			"text-decoration: line-through",
		),
		on(selector.Tag("abbr").Attr(selector.Attr("title")),
			"text-decoration: underline dotted",
		),
		on(link.Active(),
			"color: ActiveText",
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
		on(dialog,
			"position: absolute",
			"left: 0",
			"right: 0",
			"margin: auto",
			"width: fit-content",
			"height: fit-content",
			"padding: 1em",
			"border: solid",
			"background-color: Canvas",
			"color: CanvasText",
		),
		on(dialog.Modal(),
			"position: fixed",
			"overflow: auto",
			"top: 0",
			"bottom: 0",
			"max-width: calc(100% - 6px - 2em)",
			"max-height: calc(100% - 6px - 2em)",
		),
		on(selector.Any().Backdrop(),
			"display: block",
			"position: fixed",
			"inset: 0",
		),
		on(dialog.Backdrop(),
			"background-color: rgba(0, 0, 0, 0.1)",
		),
		on(selector.Any().PopoverOpen().Backdrop(),
			"pointer-events: none !important",
			"background-color: transparent",
		),
		on(dialog.Not(selector.Any().Attr(selector.Attr("open"))),
			"display: none",
		),
		on(popover,
			"position: fixed",
			"inset: 0",
			"width: fit-content",
			"height: fit-content",
			"margin: auto",
			"border: solid",
			"padding: 0.25em",
			"overflow: auto",
			"color: CanvasText",
			"background-color: Canvas",
		),
		on(popover.Not(selector.Any().PopoverOpen()).Not(dialog.Attr(selector.Attr("open"))),
			"display: none",
		),
		on(dialog.PopoverOpen(),
			"display: block",
		),
	}
}
