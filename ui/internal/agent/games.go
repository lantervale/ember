package agent

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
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
		given(selector.Any(),
			style.BoxSizing(style.BorderBox),
		),
		given(selector.Tag("html"),
			style.FontSize(style.Px(16)),
			lineHeight(values.LineHeight{}),
		),
	}
}

// screen keeps a press on a game's screen from selecting its text (decision 0090).
func screen() []rule {
	return []rule{
		given(selector.Tag("html"),
			style.Margin(style.Px(0)),
			userSelect(computed.SelectNone),
		),
	}
}

// code is written in Go Mono, smaller than the text round it.
func code() []rule {
	return []rule{
		givenEach(tags("code", "kbd", "samp", "pre"),
			style.FontFamily([]string{"Go Mono", "monospace"}),
			style.FontSize(style.Em(0.8125)),
		),
	}
}

// fieldsOfTheirParent has a control write as the text round it, with no box of its own.
func fieldsOfTheirParent() []rule {
	return []rule{
		givenEach(tags("button", "input", "select", "textarea"),
			style.Margin(style.Px(0)),
			style.Padding(style.Px(0)),
			style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
			noBackground(),
			style.FontFamily(style.Inherit),
			style.FontSize(style.Inherit),
			style.FontWeight(style.Inherit),
			style.FontStyle(style.Inherit),
			style.Color(style.Inherit),
			inherited("line-height"),
			inherited("letter-spacing"),
			inherited("word-spacing"),
			style.TextAlign(style.Inherit),
			textIndent(style.Px(0)),
		),
	}
}

// focusRing shows where the keyboard is.
func focusRing() []rule {
	return []rule{
		given(selector.Any().FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Hex("#0075ff")),
			style.OutlineOffset(style.Px(1)),
		),
	}
}
