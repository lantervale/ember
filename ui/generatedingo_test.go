package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// numberedHeadings are the rules numbering the headings of a page from chapter 4, in the
// marks of a quote, a note after each.
func numberedHeadings() style.Stylesheet {
	number := style.ContentOf(
		style.CounterText("chapter", style.ListUpperRoman),
		style.Text(". "),
		style.OpenQuote,
	)
	note := style.ContentOf(
		style.CloseQuote,
		style.AttributeText("data-note"),
	)

	return style.Sheet(
		"headings",
		style.Rule(selector.Tag("body"), style.CounterReset(style.Count("chapter", 3))),
		style.Rule(
			selector.Tag("h4"),
			style.CounterIncrement(style.Count("chapter", 1)),
			style.Quotes("<", ">"),
		),
		style.Rule(selector.Tag("h4").Before(), style.Content(number)),
		style.Rule(selector.Tag("h4").After(), style.Content(note)),
	)
}

// generatedWidths are how wide the text before and after each of two headings is.
func generatedWidths(t *testing.T, sheet ui.DocumentOption) []float32 {
	t.Helper()
	first := html.H4(ui.ID("one"), ui.Attr("data-note", "!"), ui.Text("One"))
	second := html.H4(ui.ID("two"), ui.Attr("data-note", " (new)"), ui.Text("Two"))
	doc := usual.Document(sheet)
	doc.Body().Append(first, second)
	doc.Layout(geom.V2(600, 300))
	require.Empty(t, doc.Warnings())

	var widths []float32
	for _, heading := range []*ui.Node{first, second} {
		for _, after := range []bool{false, true} {
			rect, _, shown := ui.Generated(doc, heading, after)
			require.True(t, shown)
			widths = append(widths, rect.W)
		}
	}

	return widths
}

// Headings numbered by rules in Go show the numbers, the marks and the attributes a page
// spelling each out shows.
func TestHeadingsNumberedInGoShowTheirNumbersMarksAndNotes(t *testing.T) {
	spelledOut := css.CSS(`
#one::before { content: "IV. <"; }
#one::after { content: ">!"; }
#two::before { content: "V. <"; }
#two::after { content: "> (new)"; }
`)

	assert.Equal(t, generatedWidths(t, spelledOut), generatedWidths(t, ui.Styles(numberedHeadings())))
}
