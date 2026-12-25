package kit

import (
	"sync"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// Base is what a game's screen starts from, where a page starts from what HTML says: a
// width is the border box's, the screen has no margin and its text is not selected by a
// drag, a control writes as the text round it, and a ring shows the element the keyboard
// is on. Theme is the kit's own look, above it.
//
// A program gives it with ui.Defaults, between the two sets of html:
//
//	ui.Defaults(html.Defaults(), kit.Base(), html.Controls())
//
// It expects html.Defaults under it, and nothing says so when that is missing: every
// element is then a line of text, a div without a width, and what a page hides shows.
func Base() style.Stylesheet { return base() }

//nolint:gochecknoglobals // made once, shared by every Document that takes it
var base = sync.OnceValue(func() style.Stylesheet {
	return style.Sheet("kit-base",
		style.Rule(selector.Any(),
			style.BoxSizing(style.BorderBox),
		),
		style.Rule(selector.Tag("html"),
			style.FontSize(style.Px(16)),
			style.LineHeight(style.LineHeightNormal),
		),
		style.Rule(selector.Tag("html"),
			style.Margin(style.Px(0)),
			written("user-select: none"),
		),
		codeBase(),
		controlBase(),
		style.Rule(selector.Any().FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Hex("#0075ff")),
			style.OutlineOffset(style.Px(1)),
		),
	)
})

// codeBase writes code in Go Mono, smaller than the text round it.
func codeBase() style.Ruleset {
	return style.Rule(selector.Tag("code"),
		style.FontFamily([]string{"Go Mono", "monospace"}),
		style.FontSize(style.Em(0.8125)),
	).Also(
		selector.Tag("kbd"),
		selector.Tag("samp"),
		selector.Tag("pre"),
	)
}

// controlBase has a control write as the text round it, with no box of its own.
func controlBase() style.Ruleset {
	return style.Rule(selector.Tag("button"),
		style.Margin(style.Px(0)),
		style.Padding(style.Px(0)),
		style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
		written("background: none"),
		style.FontFamily(style.Inherit),
		style.FontSize(style.Inherit),
		style.FontWeight(style.Inherit),
		style.FontStyle(style.Inherit),
		style.Color(style.Inherit),
		style.LineHeight(style.Inherit),
		style.LetterSpacing(style.Inherit),
		written("word-spacing: inherit"),
		style.TextAlign(style.Inherit),
		written("text-indent: 0px"),
	).Also(
		selector.Tag("input"),
		selector.Tag("select"),
		selector.Tag("textarea"),
	)
}

// written is the declarations of text, for the properties ui/style has no function for.
// It panics on what CSS does not read, which is a mistake in kit's own rules.
func written(text string) style.Group {
	declarations, warnings := css.ParseInline(text)
	if len(warnings) > 0 {
		panic("kit: " + warnings[0].Error())
	}

	group := make(style.Group, 0, len(declarations))
	for _, declaration := range declarations {
		group = append(group, declaration)
	}

	return group
}
