package agent

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// rootFamily writes a page in the Go font.
func rootFamily() []rule {
	return []rule{
		given(selector.Tag("html"),
			style.FontFamily([]string{"Go", "sans-serif"}),
		),
	}
}

// rootLook sizes every element by its border, and the text of the page.
func rootLook() []rule {
	return []rule{
		on(selector.Any(),
			"box-sizing: border-box",
		),
		on(selector.Tag("html"),
			"font-size: 16px",
			"line-height: normal",
		),
	}
}

// screen keeps a press on a game's screen from selecting its text (decision 0090).
func screen() []rule {
	return []rule{
		on(selector.Tag("html"),
			"margin: 0",
			"user-select: none",
		),
	}
}

// code is written in Go Mono, smaller than the text round it.
func code() []rule {
	return []rule{
		onEach(tags("code", "kbd", "samp", "pre"),
			`font-family: "Go Mono", monospace`,
			"font-size: 0.8125em",
		),
	}
}

// fieldsOfTheirParent has a control write as the text round it, with no box of its own.
func fieldsOfTheirParent() []rule {
	return []rule{
		onEach(tags("button", "input", "select", "textarea"),
			"margin: 0",
			"padding: 0",
			"border: 0",
			"background: none",
			"font-family: inherit",
			"font-size: inherit",
			"font-weight: inherit",
			"font-style: inherit",
			"color: inherit",
			"line-height: inherit",
			"letter-spacing: inherit",
			"word-spacing: inherit",
			"text-align: inherit",
			"text-indent: 0",
		),
	}
}

// focusRing shows where the keyboard is.
func focusRing() []rule {
	return []rule{
		on(selector.Any().FocusVisible(),
			"outline: 2px solid #0075ff",
			"outline-offset: 1px",
		),
	}
}
