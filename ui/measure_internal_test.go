package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"

	"github.com/lantervale/ember/internal/dom"
)

// measured is the width of n once d is measured.
func measured(d *Document, n *Node) float32 {
	d.Measure(page)

	return d.BorderBox(n).W
}

func TestAFontThatArrivesBetweenTwoMeasuresWaitsForTheFrame(t *testing.T) {
	files := &fontFiles{files: map[string][]byte{"heavy.ttf": gobold.TTF}}
	d := usualDocument(FetchFonts(noneHeld(files.fetch)), sheetText(`
@font-face { font-family: Heavy; src: url(heavy.ttf); }
span { font-family: Heavy, sans-serif; }`))
	word := Span(Text(wrapped))
	d.Body().Append(word)

	before := measured(d, word)
	d.pageFonts.Wait()
	after := measured(d, word)

	assert.Equal(t, []string{"heavy.ttf"}, files.asked(), "a measure asks for the fonts its text needs")
	assert.Equal(t, before, after)
	assert.Equal(t, 1, d.FontsLoading(), "on its way until a frame takes it")

	d.Layout(page)

	assert.Greater(t, d.BorderBox(word).W, before, "the frame's layout takes it in")
	assert.Zero(t, d.FontsLoading())
	assert.Equal(t, d.BorderBox(word).W, measured(d, word), "and the measures after it have it")
}

func TestAnImageThatArrivesBetweenTwoMeasuresWaitsForTheFrame(t *testing.T) {
	var shown *Node
	a := arrive(t, "", map[string][]byte{"wide.png": picture(t, 90, 20)}, func() []*Node {
		shown = Img(Attr("src", "wide.png"))

		return []*Node{shown}
	})
	before := measured(a.d, shown)

	a.d.fetching.landed = append(a.d.fetching.landed, a.held["wide.png"])
	after := measured(a.d, shown)

	assert.Equal(t, before, after)
	assert.Equal(t, 1, a.d.ImagesLoading())

	a.d.Layout(page)

	assert.Equal(t, float32(90), a.d.BorderBox(shown).W)
	assert.Zero(t, a.d.ImagesLoading())
}

func TestASheetThatArrivesBetweenTwoMeasuresWaitsForTheFrame(t *testing.T) {
	fetch := func(string, string) ([]byte, error) { return []byte(".item { width: 90px }"), nil }
	d := usualDocument(fetchSheets(fetch), sheetText(`@import "wide.css";`))
	item := Div(Class("item"))
	d.Body().Append(item)

	before := measured(d, item)
	d.pageSheets.Wait()
	after := measured(d, item)

	assert.Equal(t, before, after)
	assert.Equal(t, 1, d.SheetsLoading())

	d.Layout(page)

	assert.Equal(t, float32(90), d.BorderBox(item).W)
}

func TestAMeasureAsksForTheImagesOfThePage(t *testing.T) {
	fetcher := &asked{pictures: map[string][]byte{"wide.png": picture(t, 90, 20)}}
	d := usualDocument(FetchImages(fetcher.fetch))
	shown := Img(Attr("src", "wide.png"))
	d.Body().Append(shown)

	d.Measure(page)
	d.fetching.Wait()
	d.Layout(page)

	assert.Equal(t, float32(90), d.BorderBox(shown).W)
}

func TestAMeasureTakesInWhatAScriptChanged(t *testing.T) {
	d := usualDocument(sheetText(".wide { width: 200px }"))
	item := Div(Class("item"))
	d.Body().Append(item)
	d.Layout(page)

	item.AddClass("wide")

	assert.Equal(t, float32(200), measured(d, item))

	added := Div(Class("wide"))
	d.Body().Append(added)

	assert.Equal(t, float32(200), measured(d, added))
	require.NotNil(t, dom.Data(added).Style)
}

func TestAFrameAfterAMeasureOfAnotherSizeLaysOutAtItsOwn(t *testing.T) {
	d := usualDocument(sheetText("body { margin: 0 }"))
	item := Div()
	d.Body().Append(item)
	d.Measure(page)

	half := page.Scale(0.5)
	d.Layout(half)

	assert.Equal(t, half.X, d.BorderBox(item).W)
}
