package ui_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // the files the tests read, never changed
var fontFiles = fstest.MapFS{
	"fonts/mono (size 12).ttf": {Data: gomono.TTF},
	"fonts/bold.ttf":           {Data: gobold.TTF},
	"fonts/broken.ttf":         {Data: []byte("no font")},
	"mono.css":                 {Data: []byte(`@font-face { font-family: Mine; src: url("fonts/mono (size 12).ttf") }`)},
	"bold.css":                 {Data: []byte(`@font-face { font-family: Mine; src: url(fonts/bold.ttf) }`)},
}

// inMine is a Document of opts holding a word in the family Mine.
func inMine(opts ...ui.DocumentOption) (*ui.Document, *ui.Node) {
	families := []string{"Mine", "sans-serif"}
	mine := style.Sheet("mine", style.Rule(selector.Tag("span"), style.FontFamily(families)))
	word := html.Span(ui.Text("illuminated"))

	given := []ui.DocumentOption{ui.Styles(mine)}
	doc := usual.Document(append(given, opts...)...)
	doc.Body().Append(word)

	return doc, word
}

func wordWidth(doc *ui.Document, word *ui.Node) float32 {
	doc.Layout(geom.V2(800, 600))

	return doc.BorderBox(word).W
}

func TestAFontGivenInGoDrawsAsAFontFace(t *testing.T) {
	t.Parallel()
	none, unnamed := inMine()
	asText, texts := inMine(embercss.Stylesheet(fontFiles, "mono.css"))
	inGo, gos := inMine(ui.FontFace("Mine", fontFiles, "fonts/mono (size 12).ttf"))

	want := wordWidth(asText, texts)

	require.NotEqual(t, wordWidth(none, unnamed), want)
	assert.InDelta(t, want, wordWidth(inGo, gos), 0)
	assert.Equal(t, dom.BorderBoxOf(texts), dom.BorderBoxOf(gos), "its line as high")
	assert.Empty(t, inGo.Warnings())
	assert.Len(t, inGo.StyleSheets(), 1, "a font is no sheet")
}

func TestAFontGivenInGoStaysWhenTheSheetsChange(t *testing.T) {
	t.Parallel()
	doc, word := inMine(ui.FontFace("Mine", fontFiles, "fonts/mono (size 12).ttf"))
	before := wordWidth(doc, word)

	added := embercss.AddSheet(doc, "p { color: red }")

	assert.InDelta(t, before, wordWidth(doc, word), 0)
	added.Remove()
	assert.InDelta(t, before, wordWidth(doc, word), 0)
}

func TestOfTwoFontsOfAFamilyTheLaterDraws(t *testing.T) {
	t.Parallel()
	mono := ui.FontFace("Mine", fontFiles, "fonts/mono (size 12).ttf")
	bold := ui.FontFace("Mine", fontFiles, "fonts/bold.ttf")
	alone, word := inMine(bold)
	want := wordWidth(alone, word)

	for name, options := range map[string][]ui.DocumentOption{
		"of two in Go":                  {mono, bold},
		"a sheet's, given after":        {mono, embercss.Stylesheet(fontFiles, "bold.css")},
		"a sheet's, though it is first": {embercss.Stylesheet(fontFiles, "bold.css"), mono},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			doc, both := inMine(options...)

			assert.InDelta(t, want, wordWidth(doc, both), 0)
		})
	}
}

func TestAFontThatCannotBeReadIsAWarning(t *testing.T) {
	t.Parallel()
	none, unnamed := inMine()
	without := wordWidth(none, unnamed)

	for file, want := range map[string]string{
		"fonts/lost.ttf":   `ui: font "Mine": open fonts/lost.ttf: file does not exist`,
		"fonts/broken.ttf": `ui: font "Mine": fonts/broken.ttf: `,
	} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			doc, word := inMine(ui.FontFace("Mine", fontFiles, file))

			assert.InDelta(t, without, wordWidth(doc, word), 0, "the next family of the list")
			embercss.AddSheet(doc, "p { color: red }")
			wordWidth(doc, word)

			require.Len(t, doc.Warnings(), 1)
			assert.ErrorContains(t, doc.Warnings()[0], want)
		})
	}
}

func TestAFontWithoutAFamilyIsAWarning(t *testing.T) {
	t.Parallel()

	doc, _ := inMine(ui.FontFace("", fontFiles, "fonts/bold.ttf"))

	require.Len(t, doc.Warnings(), 1)
	assert.EqualError(t, doc.Warnings()[0], "ui: font fonts/bold.ttf: no family name")
}
