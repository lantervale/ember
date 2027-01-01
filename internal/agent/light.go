package agent

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// browserLook follows the other rules in the user-agent sheet of a Document
// whose sheets are read as a browser's: a width is the content's, as in
// a browser's own sheet, but for the controls Chrome sizes by their
// border box (TestChromeSizesTheSameBoxesByTheirBorder), and the page's
// text is selected as a browser's is, where a game's screen takes no
// selection but where it asks for one (decision 0090). A field's text
// starts at its start whatever its parent's text-align, as Chrome's
// (TestChromeAlignsTheTextOfControlsAsABrowsersSheetDoes), where a
// game's takes its parent's; so do a control's letter and word spacing,
// its case and its text shadow start from none
// (TestChromeSpacesTheTextOfControlsAsABrowsersSheetDoes). A control's
// text is its scheme's, as Chrome's, where a game's takes its parent's
// colour, and its font Chrome's small control font, 13.33px Arial (a
// textarea's monospace) at a normal line height, where a game's takes
// its parent's (TestChromeFontsTheControlsAsABrowsersSheetDoes); a
// text field takes its parent's white-space, a button's or a select's
// keeps it as written, and an option's on one line. A textarea takes
// resize: auto, Chrome's grip the user drags, where a game's takes none
// but where its sheet asks (decision 0213). The root's size is medium
// and code's font monospace, at the size a browser gives text in its
// default monospace font (decision 0259), where a game's is 16px and its
// code's 0.8125em of Go Mono.
func browserLook() []rule {
	return []rule{
		given(selector.Any(),
			style.BoxSizing(style.ContentBox),
		),
		givenEach(
			subjects(
				selector.Tag("button"),
				selector.Tag("select"),
				selector.Tag("table"),
				selector.Tag("progress"),
				selector.Tag("meter"),
				inputOf("checkbox"),
				inputOf("radio"),
				inputOf("button"),
				inputOf("submit"),
				inputOf("reset"),
				inputOf("search"),
				inputOf("color"),
			),
			style.BoxSizing(style.BorderBox),
		),
		givenEach(tags("input", "select", "textarea"),
			style.Color(system("fieldtext")),
		),
		givenEach(
			subjects(
				selector.Tag("button"),
				inputOf("button"),
				inputOf("submit"),
				inputOf("reset"),
				inputOf("color"),
			),
			style.Color(system("buttontext")),
		),
		given(selector.Tag("html"),
			keyword("user-select", style.Initial),
		),
		givenEach(tags("input", "select", "textarea"),
			style.TextAlign(style.TextAlignStart),
		),
		givenEach(subjects(inputOf("button"), inputOf("submit"), inputOf("reset")),
			style.TextAlign(style.TextAlignCenter),
		),
		givenEach(tags("button", "input", "select", "textarea"),
			said("letter-spacing", style.Size{}),
			said("word-spacing", style.Size{}),
			textAsWritten(),
			style.TextShadow(style.NoShadow),
		),
		givenEach(tags("button", "input", "select", "textarea"),
			font(style.Px(13.333333), "Arial"),
		),
		given(selector.Tag("textarea"),
			style.FontFamily("monospace"),
			said("resize", computed.ResizeBoth),
		),
		given(selector.Tag("input"),
			style.WhiteSpace(style.Inherit),
		),
		givenEach(subjects(inputOf("button"), inputOf("submit"), inputOf("reset"), selector.Tag("select")),
			style.WhiteSpace(style.WhiteSpacePre),
		),
		givenEach(subjects(selector.Tag("select").ListBox(), selector.Tag("option")),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
		given(selector.Tag("html"),
			style.FontSize(style.FontSizeMedium),
		),
		givenEach(tags("code", "kbd", "samp", "pre"),
			style.FontFamily("monospace"),
			style.FontSize(style.Inherit),
		),
	}
}

// neverDrawn says of the elements of a page that have no box what a program that asks for
// their style is told.
func neverDrawn() []rule {
	return []rule{
		givenEach(tags(dom.UndrawnNames()...),
			style.Display(style.DisplayNone),
		),
	}
}
