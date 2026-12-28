package css_test

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// contentDeclarations are what a pseudo-element holds, by the text of each.
func contentDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"content: none":    style.Content(style.NoContent),
		"content: initial": style.Content(style.Initial),

		`content: "→ "`:           style.Content(style.ContentOf(style.Text("→ "))),
		`content: ""`:             style.Content(style.ContentOf(style.Text(""))),
		`content: "a \"b\" \\ c"`: style.Content(style.ContentOf(style.Text(`a "b" \ c`))),
		`content: url("a.png")`:   style.Content(style.ContentOf(style.ContentPicture("a.png"))),

		"content: open-quote close-quote": style.Content(style.ContentOf(
			style.OpenQuote,
			style.CloseQuote,
		)),
		`content: counter(chapter, upper-roman) ". "`: style.Content(style.ContentOf(
			style.CounterText("chapter", style.ListUpperRoman),
			style.Text(". "),
		)),
		"content: counter(chapter)": style.Content(style.ContentOf(
			style.CounterText("chapter", style.ListDecimal),
		)),
		"content: counter(chapter, square)": style.Content(style.ContentOf(
			style.CounterText("chapter", style.ListSquare),
		)),
		"content: counter(none)": style.Content(style.ContentOf(
			style.CounterText("none", style.ListDecimal),
		)),
		`content: counters(section, ".")`: style.Content(style.ContentOf(
			style.CountersText("section", ".", style.ListDecimal),
		)),
		`content: counters(section, "-", lower-alpha)`: style.Content(style.ContentOf(
			style.CountersText("section", "-", style.ListLowerAlpha),
		)),
		`content: counter(two\ words)`: style.Content(style.ContentOf(
			style.CounterText("two words", style.ListDecimal),
		)),
	}
}

// countDeclarations are the counters an element moves, and the marks of its quotes, by
// the text of each.
func countDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"counter-reset: chapter 0":           style.CounterReset(style.Count("chapter", 0)),
		"counter-reset: none":                style.CounterReset(),
		"counter-increment: chapter 1":       style.CounterIncrement(style.Count("chapter", 1)),
		"counter-increment: chapter -2":      style.CounterIncrement(style.Count("chapter", -2)),
		"counter-increment: chapter 1 all 2": style.CounterIncrement(style.Count("chapter", 1), style.Count("all", 2)),
		"counter-set: Chapter 7":             style.CounterSet(style.Count("Chapter", 7)),
		`counter-set: \32 x 7`:               style.CounterSet(style.Count("2x", 7)),

		`quotes: "«" "»"`:         style.Quotes("«", "»"),
		`quotes: "«" "»" "‹" "›"`: style.Quotes("«", "»", "‹", "›"),
		"quotes: none":            style.Quotes(),
	}
}

func TestGeneratedTextInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, contentDeclarations())
	saysAsWritten(t, countDeclarations())
}

// refusedContent are values the types let these properties be given that CSS has no
// text for, by a text CSS refuses in their place.
func refusedContent() map[string]style.Declaration {
	return map[string]style.Declaration{
		"content: / none": style.Content(style.ContentOf()),
		"content: url() x": style.Content(style.ContentOf(
			style.ContentPicture(""),
		)),
		"content: counter()": style.Content(style.ContentOf(
			style.CounterText("", style.ListDecimal),
		)),
		"content: counter(inherit)": style.Content(style.ContentOf(
			style.CounterText("inherit", style.ListDecimal),
		)),
		`content: counters(Revert, ".")`: style.Content(style.ContentOf(
			style.CountersText("Revert", ".", style.ListDecimal),
		)),
		"content: counter(chapter, inherit)": style.Content(style.ContentOf(
			style.CounterText("chapter", style.ListCounter("inherit")),
		)),

		"counter-reset: 1":          style.CounterReset(style.Count("", 1)),
		"counter-increment: none 1": style.CounterIncrement(style.Count("none", 1)),
		"counter-set: unset 1":      style.CounterSet(style.Count("unset", 1)),
		"counter-reset: revert 1":   style.CounterReset(style.Count("revert", 1)),
		"counter-increment: a 1 1":  style.CounterIncrement(style.Count("a", 1), style.Count("", 1)),

		`quotes: "«"`:         style.Quotes("«"),
		`quotes: "«" "»" "‹"`: style.Quotes("«", "»", "‹"),
	}
}

// unstyledCounters are counters in the style none, by the text of each. CSS has none
// for no counter style (css-counter-styles-3), and WPT holds them to be invalid. Chrome
// 158 takes them.
func unstyledCounters() map[string]style.Declaration {
	return map[string]style.Declaration{
		"content: counter(chapter, none)": style.Content(style.ContentOf(
			style.CounterText("chapter", style.ListNone),
		)),
		`content: counter(chapter, none) "z"`: style.Content(style.ContentOf(
			style.CounterText("chapter", style.ListNone),
			style.Text("z"),
		)),
		`content: counters(chapter, ".", none)`: style.Content(style.ContentOf(
			style.CountersText("chapter", ".", style.ListNone),
		)),
	}
}

func TestASheetDropsFromGoTheGeneratedTextATextDoesNotTake(t *testing.T) {
	t.Parallel()

	dropped := refusedContent()
	maps.Copy(dropped, unstyledCounters())
	for text, declaration := range dropped {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}

// attributeContent is the text of an attribute, which a text leaves to the element where
// Go says it, by the text of each.
func attributeContent() map[string]style.Declaration {
	return map[string]style.Declaration{
		"content: attr(data-note)": style.Content(style.ContentOf(
			style.AttributeText("data-note"),
		)),
		`content: "(" attr(title) ")"`: style.Content(style.ContentOf(
			style.Text("("),
			style.AttributeText("Title"),
			style.Text(")"),
		)),
	}
}

func TestTheTextOfAnAttributeIsWrittenInGoAsInCSS(t *testing.T) {
	t.Parallel()

	for text, declaration := range attributeContent() {
		sheet, refused := cascade.SheetOf("sheet", style.Rule(selector.Any(), declaration))
		require.Empty(t, refused, text)

		said, err := css.RuleText(sheet.Rules[0].Rule)

		require.NoError(t, err)
		assert.Equal(t, "* { "+text+"; }", said)
	}
}

func TestASheetDropsTheTextOfAnAttributeOfNoName(t *testing.T) {
	t.Parallel()
	nameless := style.Content(style.ContentOf(style.AttributeText("")))

	sheet, refused := cascade.SheetOf("sheet", style.Rule(selector.Any(), nameless))

	assert.Len(t, refused, 1)
	assert.Empty(t, sheet.Rules[0].Declarations())
}
