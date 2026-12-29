package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// styledPage is a Document whose sheet has every div 200 points wide, with n in it.
func styledPage(n *ui.Node) *ui.Document {
	doc := usual.Document(css.CSS("div { width: 200px; height: 9px }"))
	doc.Body().Append(n)
	doc.Layout(geom.V2(640, 400))

	return doc
}

func TestAnElementIsStyledWhereItIsMade(t *testing.T) {
	t.Parallel()
	item := html.Div(ui.Styled(
		style.Width(style.Px(40)),
		style.PaddingXY(style.Px(3), style.Px(5)),
	))

	doc := styledPage(item)
	left, _ := css.ComputedValue(doc, item, "padding-left")
	top, _ := css.ComputedValue(doc, item, "padding-top")

	assert.InDelta(t, 40, doc.BorderBox(item).W, 0.01, "over the sheet's")
	assert.Equal(t, "3px", left)
	assert.Equal(t, "5px", top)
}

func TestAnElementIsStyledAgainWhileItShows(t *testing.T) {
	t.Parallel()
	item := html.Div(ui.Styled(style.Width(style.Px(40)), style.Height(style.Px(20))))
	doc := styledPage(item)

	ui.SetStyled(item, style.Width(style.Px(60)))
	doc.Layout(geom.V2(640, 400))

	assert.InDelta(t, 60, doc.BorderBox(item).W, 0.01)
	assert.InDelta(t, 20, doc.BorderBox(item).H, 0.01, "a property not given again stays")
}

// Both are the element's own style: on a property both give, the one written last wins.
func TestOfATypedStyleAndTheStyleAttributeTheLastWrittenWins(t *testing.T) {
	t.Parallel()
	typed := ui.Styled(style.Width(style.Px(40)))
	text := css.Style("width: 30px")

	for name, c := range map[string]struct {
		args []ui.Arg
		want string
	}{
		"typed after text":               {[]ui.Arg{text, typed}, "40px"},
		"text after typed":               {[]ui.Arg{typed, text}, "30px"},
		"typed after an important text":  {[]ui.Arg{css.Style("width: 30px !important"), typed}, "30px"},
		"another property's text after":  {[]ui.Arg{typed, css.Style("color: red")}, "40px"},
		"the whole attribute is written": {[]ui.Arg{text, typed, css.Style("color: red")}, "30px"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			item := html.Div(c.args...)
			doc := styledPage(item)

			got, _ := css.ComputedValue(doc, item, "width")

			assert.Equal(t, c.want, got)
		})
	}
}

// The attribute is what a script reads and a sheet's [style] matches: a typed value
// is not in it, as a value of a sheet is not.
func TestTheStyleAttributeReadsBackItsTextAlone(t *testing.T) {
	t.Parallel()
	item := html.Div(css.Style("width: 30px"))
	bare := html.Div()

	ui.SetStyled(item, style.Width(style.Px(40)))
	ui.SetStyled(bare, style.Width(style.Px(40)))
	doc := styledPage(item)
	computed, _ := css.ComputedValue(doc, item, "width")

	assert.Equal(t, "width: 30px", dom.StyleText(item))
	assert.Empty(t, dom.StyleText(bare))
	assert.Equal(t, "40px", computed)
}

func TestRevertLayerGivesAPropertyBackToTheSheets(t *testing.T) {
	t.Parallel()
	item := html.Div(ui.Styled(style.Width(style.Px(40))))
	doc := styledPage(item)

	ui.SetStyled(item, style.Width(style.RevertLayer))
	doc.Layout(geom.V2(640, 400))

	assert.InDelta(t, 200, doc.BorderBox(item).W, 0.01)
}

func TestAValueItsPropertyRefusesIsAWarningAndChangesNothing(t *testing.T) {
	t.Parallel()
	item := html.Div(
		ui.ID("item"),
		ui.Styled(style.Width(style.Px(-5)), style.Height(style.Px(20))),
	)

	doc := styledPage(item)
	doc.Layout(geom.V2(500, 400))
	ui.SetStyled(item, style.Height(style.Px(30)))
	doc.Layout(geom.V2(500, 400))

	assert.InDelta(t, 200, doc.BorderBox(item).W, 0.01, "the sheet's")
	assert.InDelta(t, 30, doc.BorderBox(item).H, 0.01, "the others stand")
	require.Len(t, doc.Warnings(), 1, "told once")
	assert.ErrorContains(t, doc.Warnings()[0], "<div#item> style")
	assert.ErrorContains(t, doc.Warnings()[0], "width does not take -5px")
	for _, match := range css.MatchedRules(doc, item) {
		for _, declaration := range match.Declarations {
			assert.False(t, match.Origin == css.Inline && declaration.Name == "width", "a tool does not show it")
		}
	}
}

func TestAValueRefusedUnderTheTextOfTheAttributeChangesNothingEither(t *testing.T) {
	t.Parallel()
	item := html.Div(
		ui.Styled(style.Width(style.Px(-5))),
		css.Style("height: 20px"),
	)

	doc := styledPage(item)

	assert.InDelta(t, 200, doc.BorderBox(item).W, 0.01, "the sheet's")
	assert.InDelta(t, 20, doc.BorderBox(item).H, 0.01)
	assert.Len(t, doc.Warnings(), 1)
}

func TestAColourGivenByItsDigitsIsReadAsGiven(t *testing.T) {
	t.Parallel()

	for _, digits := range []string{"#ff000080", "#ff000040", "#12345678"} {
		t.Run(digits, func(t *testing.T) {
			t.Parallel()
			item := html.Div(ui.Styled(style.BackgroundColor(style.Hex(digits))))

			doc := styledPage(item)
			shown, _ := css.ComputedValue(doc, item, "background-color")

			assert.Equal(t, digits, shown)
		})
	}
}
