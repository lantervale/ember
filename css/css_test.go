package css_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

// page is a Document of opts laid out with item in its body.
func page(item *ui.Node, opts ...ui.DocumentOption) *ui.Document {
	doc := usual.Document(opts...)
	doc.Body().Append(item)
	doc.Layout(geom.V2(400, 300))

	return doc
}

func width(t *testing.T, doc *ui.Document, n *ui.Node) string {
	t.Helper()
	value, known := css.ComputedValue(doc, n, "width")
	require.True(t, known)

	return value
}

func TestASheetGivenToADocumentStylesIt(t *testing.T) {
	t.Parallel()
	files := fstest.MapFS{"page.css": {Data: []byte("div { width: 20px }")}}

	for name, given := range map[string]ui.DocumentOption{
		"text":     css.CSS("div { width: 20px }"),
		"file":     css.Stylesheet(files, "page.css"),
		"prepared": css.CSSPrepared(css.PrepareSheet("div { width: 20px }")),
		"in media": css.CSS("div { width: 20px }", css.InMedia("(min-width: 100px)")),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			item := html.Div()
			assert.Equal(t, "20px", width(t, page(item, given), item))
		})
	}
}

func TestAStyleOnAnElement(t *testing.T) {
	t.Parallel()
	item := html.Div(css.Style("width: 20px"))
	doc := page(item)
	assert.Equal(t, "20px", width(t, doc, item))

	css.SetStyle(item, "width: 30px")

	assert.Equal(t, "30px", width(t, doc, item))
}

func TestAStyleAddsToThoseBeforeIt(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		before ui.Arg
		want   string
	}{
		"nothing before":           {ui.Class("item"), "width: 7px"},
		"another style":            {css.Style("width: 3px; height: 2px"), "width: 3px; height: 2px; width: 7px"},
		"one ended by a semicolon": {css.Style("width: 3px; "), "width: 3px; width: 7px"},
		"the style attribute":      {ui.Attr("style", "width: 3px"), "width: 3px; width: 7px"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			item := html.Div(c.before, css.Style("width: 7px"))

			assert.Equal(t, c.want, dom.StyleText(item))
			assert.Equal(t, "7px", width(t, page(item), item), "the later value")
		})
	}
}

func TestAStyleKeepsWhatTheKitGaveBefore(t *testing.T) {
	t.Parallel()
	item := kit.Row(kit.Padding(4), css.Style("padding-left: 9px"))
	doc := page(item)

	left, _ := css.ComputedValue(doc, item, "padding-left")
	right, _ := css.ComputedValue(doc, item, "padding-right")

	assert.Equal(t, "9px", left)
	assert.Equal(t, "4px", right)
}

func TestASheetChangesWhileItsDocumentShows(t *testing.T) {
	t.Parallel()
	item := html.Div()
	doc := page(item)

	sheet := css.AddSheet(doc, "div { width: 20px }")
	assert.Equal(t, "20px", width(t, doc, item))
	css.InsertSheet(doc, sheet, "div { width: 1px }")
	assert.Equal(t, "20px", width(t, doc, item), "the later sheet wins")

	css.Replace(sheet, "div { width: 30px }")
	assert.Equal(t, "30px", width(t, doc, item))
	assert.Equal(t, "div { width: 30px }", css.Text(sheet))

	require.NoError(t, css.InsertRule(sheet, 1, "div { width: 40px }"))
	assert.Equal(t, "40px", width(t, doc, item))

	css.SetMedia(sheet, "print")
	assert.Equal(t, "print", css.MediaText(sheet))
	assert.Equal(t, "1px", width(t, doc, item), "what is left is the sheet before it")
}

func TestAPreparedSheetTakesItsPlace(t *testing.T) {
	t.Parallel()
	item := html.Div()
	doc := page(item)

	last := css.AddPrepared(doc, css.PrepareSheet("div { width: 20px }"))
	css.InsertPrepared(doc, last, css.PrepareSheet("div { width: 1px }"))

	assert.Equal(t, "20px", width(t, doc, item))
	assert.Len(t, doc.StyleSheets(), 2)
}

func TestTheStyleOfAnElementIsReadBack(t *testing.T) {
	t.Parallel()
	item := html.Div()
	doc := page(item, css.CSS("div { width: 20px } div::before { content: ''; color: red }"))

	matched := css.MatchedRules(doc, item)
	require.NotEmpty(t, matched)
	assert.Equal(t, css.Author, matched[0].Origin)
	assert.NotEmpty(t, css.ComputedStyle(doc, item))

	before, known := css.ComputedValueBeforeLayout(doc, item, "width")
	assert.True(t, known)
	assert.Equal(t, "20px", before)

	color, known := css.ComputedPseudoValue(doc, item, "before", "color")
	assert.True(t, known)
	assert.Equal(t, "#ff0000", color)
}

func TestACustomPropertyIsRegistered(t *testing.T) {
	t.Parallel()
	doc := page(html.Div())
	size := css.PropertyDefinition{Name: "--size", Syntax: "<length>", Initial: "5px"}

	require.NoError(t, css.RegisterProperty(doc, size))

	assert.Equal(t, []css.PropertyDefinition{size}, css.RegisteredProperties(doc))
}

func TestTheLanguageReadsText(t *testing.T) {
	t.Parallel()

	sheet, warns := css.Parse("page.css", "div { margin: 1px 2px }", css.Browser())
	require.Empty(t, warns)
	assert.Len(t, sheet.Rules, 1)

	declarations, warns := css.ParseInline("width: 20px")
	require.Empty(t, warns)
	require.Len(t, declarations, 1)
	assert.Equal(t, "20px", css.SpecifiedOf(declarations[0]))
	assert.Len(t, css.DeclaredLonghands(declarations[0]), 1)

	selectors, err := css.ParseSelectors("div, .item")
	require.NoError(t, err)
	assert.Len(t, selectors, 2)

	assert.Equal(t, "1px 2px", css.ShorthandOf("margin", []string{"1px", "2px", "1px", "2px"}))
	assert.Len(t, css.LonghandsOf("margin"), 4)
	assert.NotEmpty(t, css.ParseMediaQueries("(min-width: 100px)"))
}

func TestAnImportedSheetIsFetched(t *testing.T) {
	t.Parallel()
	asked := make(chan string, 1)
	fetch := func(url, _ string) ([]byte, error) {
		asked <- url

		return []byte("div { width: 20px }"), nil
	}

	page(html.Div(), css.FetchSheets(fetch), css.CSS(`@import "https://example.com/other.css";`))

	assert.Equal(t, "https://example.com/other.css", <-asked)
}

func TestAProgramAnimatesAnElement(t *testing.T) {
	t.Parallel()
	item := html.Div()
	doc := page(item)
	frames := []css.ScriptKeyframe{
		{Offset: 0, Declarations: "width: 0px"},
		{Offset: 1, Declarations: "width: 100px"},
	}

	animation := css.Animate(doc, item, frames, css.ScriptTiming{Duration: 1, Iterations: 1, Easing: "linear"})
	animation.Seek(0.5, true)

	assert.Equal(t, "50px", width(t, doc, item))
}

// The kept sheets are the whole program's, so this test runs beside no other.
func TestReadSheetsAreKept(t *testing.T) { //nolint:paralleltest // the cache is shared
	t.Cleanup(func() { css.KeepParsedSheets(ui.DefaultKeptSheets) })

	css.KeepParsedSheets(0)
	sheets, size := css.KeptSheets()

	assert.Zero(t, sheets)
	assert.Zero(t, size)
}
