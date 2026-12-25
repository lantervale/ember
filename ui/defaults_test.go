package ui_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// itemWidth is the width of a div of class item in a Document of opts, after html's
// defaults, which make a div a block.
func itemWidth(t *testing.T, opts ...ui.DocumentOption) float32 {
	t.Helper()
	item := ui.Div(ui.Class("item"))
	blocks := []ui.DocumentOption{ui.Defaults(html.Defaults())}
	doc := ui.NewDocument(append(blocks, opts...)...)
	doc.Body().Append(item)
	doc.Layout(geom.V2(400, 300))
	require.Empty(t, doc.Warnings())

	box, laid := doc.BoxOf(item)
	require.True(t, laid)

	return box.W
}

// widthOf is a set of one rule: what subject designates is width pixels wide.
func widthOf(subject selector.Subject, width float64) style.Stylesheet {
	return style.Sheet("set", style.Rule(subject, style.Width(style.Px(width))))
}

func TestADefaultStylesADocument(t *testing.T) {
	t.Parallel()

	assert.Equal(t, float32(120), itemWidth(t, ui.Defaults(widthOf(selector.Class("item"), 120))))
}

func TestAmongDefaultsWeightDecidesThenOrder(t *testing.T) {
	t.Parallel()
	light := widthOf(selector.Tag("div"), 10)
	heavy := widthOf(selector.Class("item"), 20)
	later := widthOf(selector.Class("item"), 30)

	assert.Equal(t, float32(20), itemWidth(t, ui.Defaults(heavy, light)), "the heavier, though it stands first")
	assert.Equal(t, float32(30), itemWidth(t, ui.Defaults(heavy, later)), "the later of two as heavy")
	assert.Equal(t, float32(20), itemWidth(t, ui.Defaults(later, heavy)))
	assert.Equal(t, float32(30), itemWidth(t, ui.Defaults(heavy), ui.Defaults(later)), "one option after another")
}

func TestAnAuthorRuleStandsAboveEveryDefault(t *testing.T) {
	t.Parallel()
	heavy := ui.Defaults(widthOf(selector.Tag("div").Class("item"), 20))
	author := embercss.CSS("div { width: 50px }")

	assert.Equal(t, float32(50), itemWidth(t, heavy, author))
	assert.Equal(t, float32(50), itemWidth(t, author, heavy), "wherever the option stands")
	assert.Equal(t, float32(20), itemWidth(t, heavy, embercss.CSS("div { width: 50px } .item { width: revert }")),
		"what the author gives up is the default's")
}

func TestASetStandsAfterThoseBeforeIt(t *testing.T) {
	t.Parallel()
	dialog := ui.Dialog(ui.Attr("open", ""))
	doc := ui.NewDocument(
		ui.Defaults(html.Defaults(), widthOf(selector.Tag("dialog"), 200)),
		embercss.CSS("dialog { padding: 0; border: 0 }"),
	)
	doc.Body().Append(dialog)
	doc.Layout(geom.V2(400, 300))

	box, laid := doc.BoxOf(dialog)

	require.True(t, laid)
	assert.Equal(t, float32(200), box.W, "where html's says fit-content")
}

func TestARuleOfADefaultIsReportedAsTheUserAgents(t *testing.T) {
	t.Parallel()
	item := ui.Div(ui.Class("item"))
	doc := ui.NewDocument(ui.Defaults(widthOf(selector.Class("item"), 20)), embercss.CSS(".item { height: 5px }"))
	doc.Body().Append(item)
	doc.Layout(geom.V2(400, 300))

	matched := embercss.MatchedRules(doc, item)

	require.GreaterOrEqual(t, len(matched), 2)
	assert.Equal(t, css.Author, matched[0].Origin)
	assert.Equal(t, css.Agent, matched[1].Origin)
	assert.Equal(t, ".item", matched[1].Selector)
	assert.Equal(t, "set", matched[1].Sheet.Name)
}

func TestOneSetStylesManyDocuments(t *testing.T) {
	t.Parallel()
	shared := widthOf(selector.Class("item"), 40)

	assert.Equal(t, float32(40), itemWidth(t, ui.Defaults(shared)))
	assert.Equal(t, float32(40), itemWidth(t, ui.Defaults(shared), ui.BrowserSheets()))
}

func TestADefaultAPseudoElementDoesNotTakeIsAWarning(t *testing.T) {
	t.Parallel()
	set := widthOf(selector.Any().Placeholder(), 1)

	first := ui.NewDocument(ui.Defaults(set))
	second := ui.NewDocument(ui.Defaults(set))

	require.Len(t, first.Warnings(), 1)
	assert.Contains(t, first.Warnings()[0].Error(), "::placeholder does not take width")
	assert.Len(t, second.Warnings(), 1, "every Document that takes the set says so")
}

func TestADocumentListsItsDefaultSheetsApartFromItsAuthors(t *testing.T) {
	t.Parallel()
	first := style.Sheet("first", style.Rule(selector.Class("item"), style.Width(style.Px(1))))
	second := style.Sheet("second", style.Rule(selector.Class("item"), style.Width(style.Px(2))))

	doc := ui.NewDocument(embercss.CSS("div { width: 50px }"), ui.Defaults(first, second))

	defaults := doc.DefaultSheets()
	require.Len(t, defaults, 2)
	assert.Equal(t, "first", defaults[0].Name)
	assert.Equal(t, "second", defaults[1].Name)
	assert.Len(t, doc.Sheets(), 1)
	assert.Empty(t, ui.NewDocument(ui.Defaults()).DefaultSheets())
}

func TestADefaultSetStylesByAttributes(t *testing.T) {
	t.Parallel()
	wide := rules.Hint{
		Elements:   []string{"div"},
		Attributes: []string{"data-wide"},
		Declares: func(written []rules.Attribute) []rules.Declaration {
			pixels, err := strconv.ParseFloat(written[0].Value, 64)
			if err != nil {
				return nil
			}

			return []rules.Declaration{style.Width(style.Px(pixels))}
		},
	}
	set := rules.Hinted(style.Sheet("set"), wide)
	item := ui.Div(ui.Attr("data-wide", "120"))
	doc := ui.NewDocument(ui.Defaults(html.Defaults(), set))
	doc.Body().Append(item)
	doc.Layout(geom.V2(400, 300))

	box, _ := doc.BoxOf(item)
	assert.Equal(t, float32(120), box.W)

	item.SetAttr("data-wide", "80")
	doc.Layout(geom.V2(400, 300))

	box, _ = doc.BoxOf(item)
	assert.Equal(t, float32(80), box.W, "the attribute changed restyles its element")
}

func TestADocumentHasTheSetsItIsGivenAlone(t *testing.T) {
	t.Parallel()
	empty := style.Sheet("empty")
	displayed := func(options ...ui.DocumentOption) string {
		heading := ui.H1()
		doc := ui.NewDocument(options...)
		doc.Body().Append(heading)
		doc.Layout(geom.V2(400, 300))
		display, _ := embercss.ComputedValue(doc, heading, "display")

		return display
	}

	assert.Equal(t, "inline", displayed())
	assert.Equal(t, "inline", displayed(ui.Defaults()))
	assert.Equal(t, "block", displayed(ui.Defaults(html.Defaults())))
	assert.Equal(t, "inline", displayed(ui.Defaults(empty)))
}

func TestADocumentGivenNoLookSaysSoOnce(t *testing.T) {
	t.Parallel()
	doc := ui.NewDocument()
	doc.Body().Append(ui.H1(), ui.Div())
	doc.Layout(geom.V2(400, 300))
	doc.Layout(geom.V2(500, 300))

	require.Len(t, doc.Warnings(), 1)
	assert.Contains(t, doc.Warnings()[0].Error(), "ui.Defaults(html.Defaults(), kit.Base(), html.Controls())")
}

func TestAProgramThatWantsNoLookSaysSo(t *testing.T) {
	t.Parallel()

	assert.Empty(t, ui.NewDocument(ui.Defaults()).Warnings())
}

func TestASetWithoutTheOneItCorrectsIsRefused(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		options []ui.DocumentOption
		refused bool
	}{
		"the controls alone":     {[]ui.DocumentOption{ui.Defaults(html.Controls())}, true},
		"html's after them":      {[]ui.DocumentOption{ui.Defaults(html.Controls(), html.Defaults())}, true},
		"html's before them":     {[]ui.DocumentOption{ui.Defaults(html.Defaults(), html.Controls())}, false},
		"in an option before":    {[]ui.DocumentOption{ui.Defaults(html.Defaults()), ui.Defaults(html.Controls())}, false},
		"a set of the program's": {[]ui.DocumentOption{ui.Defaults(widthOf(selector.Tag("div"), 10))}, false},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			made := func() { ui.NewDocument(test.options...) }

			if test.refused {
				assert.PanicsWithValue(t, needsHTML, made)
				return
			}
			assert.NotPanics(t, made)
		})
	}
}

const needsHTML = "ui: html.Controls corrects html.Defaults, which must be given before it: " +
	"ui.Defaults(html.Defaults(), kit.Base(), html.Controls())"

func TestTheBoxesUIDrawsItselfKeepTheirRulesUnderAnySet(t *testing.T) {
	t.Parallel()
	empty := style.Sheet("empty")
	menu := ui.Div(ui.Attr("role", "menu"))
	tip := ui.Div(ui.Class("ember-title-tip"))
	doc := ui.NewDocument(ui.Defaults(empty))
	doc.Body().Append(menu, tip)
	doc.Layout(geom.V2(400, 300))

	closed, _ := embercss.ComputedValue(doc, menu, "display")
	placed, _ := embercss.ComputedValue(doc, tip, "position")

	assert.Equal(t, "none", closed)
	assert.Equal(t, "fixed", placed)
}
