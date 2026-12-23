package agent

import "github.com/lantervale/ember/ui/selector"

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
		on(selector.Any(),
			"box-sizing: content-box",
		),
		onEach(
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
			"box-sizing: border-box",
		),
		onEach(tags("input", "select", "textarea"),
			"color: FieldText",
		),
		onEach(
			subjects(
				selector.Tag("button"),
				inputOf("button"),
				inputOf("submit"),
				inputOf("reset"),
				inputOf("color"),
			),
			"color: ButtonText",
		),
		on(selector.Tag("html"),
			"user-select: auto",
		),
		onEach(tags("input", "select", "textarea"),
			"text-align: start",
		),
		onEach(subjects(inputOf("button"), inputOf("submit"), inputOf("reset")),
			"text-align: center",
		),
		onEach(tags("button", "input", "select", "textarea"),
			"letter-spacing: normal",
			"word-spacing: normal",
			"text-transform: none",
			"text-shadow: none",
		),
		onEach(tags("button", "input", "select", "textarea"),
			"font: 13.333333px Arial",
		),
		on(selector.Tag("textarea"),
			"font-family: monospace",
			"resize: auto",
		),
		on(selector.Tag("input"),
			"white-space: inherit",
		),
		onEach(subjects(inputOf("button"), inputOf("submit"), inputOf("reset"), selector.Tag("select")),
			"white-space: pre",
		),
		onEach(subjects(selector.Tag("select").ListBox(), selector.Tag("option")),
			"white-space: nowrap",
		),
		on(selector.Tag("html"),
			"font-size: medium",
		),
		onEach(tags("code", "kbd", "samp", "pre"),
			"font-family: monospace",
			"font-size: inherit",
		),
	}
}
