package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// shelf is a font fetcher that holds some files and fetches others, and notes the
// fetches ember ran.
type shelf struct {
	held    map[string][]byte
	fetches fontFiles
	calls   int
}

func (s *shelf) font(url, sheet string, _ RequestModifiers) ([]byte, func() ([]byte, error)) {
	s.calls++
	fetch := func() ([]byte, error) { return s.fetches.fetch(url, sheet) }

	return s.held[url], fetch
}

const heavy = `
@font-face { font-family: Heavy; src: url(first.ttf), url(second.ttf); }
span { font-family: Heavy, sans-serif; }`

// worded is a Document whose fonts fetch gives, with a word in Heavy.
func worded(fetch FontFetcher) (*Document, *Node) {
	d := usualDocument(FetchFonts(fetch), sheetText(heavy))
	word := Span(Text(wrapped))
	d.Body().Append(word)

	return d, word
}

// widthIn is the word's width in font.
func widthIn(t *testing.T, font []byte) float32 {
	t.Helper()
	d, word := worded(noneHeld(func(string, string) ([]byte, error) { return font, nil }))
	landAll(d)
	require.Empty(t, d.Warnings())

	return d.BorderBox(word).W
}

func TestAHeldFontIsUsedByTheFirstLayout(t *testing.T) {
	lays := map[string]func(*Document, geom.Vec2){"Layout": (*Document).Layout, "Measure": (*Document).Measure}
	for name, lay := range lays {
		t.Run(name, func(t *testing.T) {
			s := &shelf{held: map[string][]byte{"first.ttf": gobold.TTF}}
			d, word := worded(s.font)

			lay(d, page)

			assert.Equal(t, widthIn(t, gobold.TTF), d.BorderBox(word).W)
			assert.Zero(t, d.FontsLoading())
			assert.Empty(t, d.Warnings())
			d.pageFonts.Wait()
			assert.Empty(t, s.fetches.asked(), "a fetcher that gives both has its font held")
		})
	}
}

func TestAFontIsAskedForOnce(t *testing.T) {
	s := &shelf{held: map[string][]byte{"first.ttf": gobold.TTF, "second.ttf": gomono.TTF}}
	d, _ := worded(s.font)

	d.Layout(page)
	d.Body().Append(Span(Text("more of it")))
	d.Layout(page)

	assert.Equal(t, 2, s.calls, "one call for each entry of its src")
}

func TestHeldBytesThatAreNoFontAreAWarningAndTheNextEntryIsTried(t *testing.T) {
	t.Run("the next is held", func(t *testing.T) {
		s := &shelf{held: map[string][]byte{"first.ttf": []byte("no font"), "second.ttf": gobold.TTF}}
		d, word := worded(s.font)

		d.Layout(page)

		assert.Equal(t, widthIn(t, gobold.TTF), d.BorderBox(word).W)
		require.Len(t, d.Warnings(), 1)
		assert.ErrorContains(t, d.Warnings()[0], "first.ttf")
	})

	t.Run("the next is fetched", func(t *testing.T) {
		s := &shelf{held: map[string][]byte{"first.ttf": {}}}
		s.fetches.files = map[string][]byte{"second.ttf": gobold.TTF}
		d, word := worded(s.font)

		landAll(d)

		assert.Equal(t, widthIn(t, gobold.TTF), d.BorderBox(word).W)
		assert.Equal(t, []string{"second.ttf"}, s.fetches.asked())
		require.Len(t, d.Warnings(), 1)
		assert.ErrorContains(t, d.Warnings()[0], "first.ttf")
	})
}

func TestAHeldEntryWaitsForTheFetchOfTheOneBeforeIt(t *testing.T) {
	s := &shelf{held: map[string][]byte{"second.ttf": gomono.TTF}}
	s.fetches.files = map[string][]byte{"first.ttf": gobold.TTF}
	d, word := worded(s.font)

	landAll(d)

	assert.Equal(t, widthIn(t, gobold.TTF), d.BorderBox(word).W)

	s.fetches.files = nil
	d, word = worded(s.font)
	landAll(d)

	assert.Equal(t, widthIn(t, gomono.TTF), d.BorderBox(word).W, "the first failed")
}

func TestAFetcherThatGivesNeitherBytesNorAFetchIsAWarning(t *testing.T) {
	d, word := worded(func(string, string, RequestModifiers) ([]byte, func() ([]byte, error)) { return nil, nil })

	landAll(d)

	assert.Positive(t, d.BorderBox(word).W, "the text shows in the next family")
	assert.Zero(t, d.FontsLoading())
	require.Len(t, d.Warnings(), 2, "one an entry")
	assert.ErrorContains(t, d.Warnings()[0], "first.ttf")
}

func TestALengthInTheUnitsOfAHeldFontIsRightAtTheFirstLayout(t *testing.T) {
	boxIn := func(fetch FontFetcher) (*Document, *Node) {
		box := Div(Attr("style", "font-family: Heavy; width: 10ch"))
		d := usualDocument(FetchFonts(fetch), sheetText(heavy))
		d.Body().Append(box)

		return d, box
	}
	late, want := boxIn(noneHeld(func(string, string) ([]byte, error) { return gomono.TTF, nil }))
	landAll(late)
	s := &shelf{held: map[string][]byte{"first.ttf": gomono.TTF}}
	d, box := boxIn(s.font)

	d.Layout(page)

	assert.Equal(t, dom.BorderBoxOf(want).W, dom.BorderBoxOf(box).W)
}

func TestLoadFontsHasAHeldFontAtOnce(t *testing.T) {
	s := &shelf{held: map[string][]byte{"first.ttf": gobold.TTF}}
	d, _ := worded(s.font)

	assert.True(t, d.LoadFonts([]string{"Heavy"}, 400, false, wrapped))
	assert.Zero(t, d.FontsLoading())
}
