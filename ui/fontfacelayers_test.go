package ui_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// widthIn is the width of a line of i's in a page's Document of sheet, whose
// font-family custom draws in mono.ttf (Go Mono) or wide.ttf (Go
// Regular); appended is a sheet added once it is laid out.
func widthIn(t *testing.T, sheet, appended string) float32 {
	t.Helper()
	files := map[string][]byte{"mono.ttf": gomono.TTF, "wide.ttf": goregular.TTF}
	fetch := func(url, _ string) ([]byte, error) { return files[url], nil }
	d := usual.Document(
		ui.BrowserSheets(),
		ui.FetchFonts(usual.NoneHeld(fetch)),
		css.CSS(`span { font: 20px custom; }`+sheet),
	)
	line := html.Span(ui.Text("iiiiiiiiii"))
	d.Body().Append(html.Div(line))
	size := geom.V2(600, 200)
	if appended != "" {
		d.Layout(size)
		css.AddSheet(d, appended)
	}
	require.Eventually(t, func() bool {
		d.Layout(size)
		return d.FontsLoading() == 0
	}, 5*time.Second, 5*time.Millisecond)
	d.Layout(size)

	return d.BorderBox(line).W
}

func TestAFontFaceOfAStrongerLayerWinsWhereverItStands(t *testing.T) {
	mono := widthIn(t, `@font-face { font-family: custom; src: url(mono.ttf); }`, "")
	wide := widthIn(t, `@font-face { font-family: custom; src: url(wide.ttf); }`, "")
	require.NotEqual(t, mono, wide, "the two faces tell apart")

	for _, c := range []struct{ name, sheet, appended string }{
		{"no layer over a layer after it",
			`@font-face { font-family: custom; src: url(mono.ttf); }
			@layer { @font-face { font-family: custom; src: url(wide.ttf); } }`, ""},
		{"the later layer over the earlier",
			`@layer base, override;
			@layer override { @font-face { font-family: custom; src: url(mono.ttf); } }
			@layer base { @font-face { font-family: custom; src: url(wide.ttf); } }`, ""},
		{"over a weaker layer's appended after",
			`@layer base, override;
			@layer override { @font-face { font-family: custom; src: url(mono.ttf); } }`,
			`@layer base { @font-face { font-family: custom; src: url(wide.ttf); } }`},
	} {
		assert.InDelta(t, mono, widthIn(t, c.sheet, c.appended), 0.01, c.name)
	}
	assert.InDelta(t, wide, widthIn(t, `@font-face { font-family: custom; src: url(mono.ttf); }
		@font-face { font-family: custom; src: url(wide.ttf); }`, ""), 0.01, "with no layer the last wins")
}

func TestLoadingFontsAsksForTheFaceOfTheStrongestLayerOfASheetJustAdded(t *testing.T) {
	files := map[string][]byte{"mono.ttf": gomono.TTF, "wide.ttf": goregular.TTF}
	var mu sync.Mutex
	asked := map[string]bool{}
	fetch := func(url, _ string) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		asked[url] = true

		return files[url], nil
	}
	d := usual.Document(ui.BrowserSheets(), ui.FetchFonts(usual.NoneHeld(fetch)), css.CSS(`span { font: 20px custom; }`))
	d.Body().Append(html.Div(html.Span(ui.Text("iiii"))))
	d.Layout(geom.V2(600, 200))

	css.AddSheet(d, `@font-face { font-family: custom; src: url(mono.ttf); }
@layer { @font-face { font-family: custom; src: url(wide.ttf); } }`)
	d.LoadFonts([]string{"custom"}, 400, false, "i")

	assert.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()

		return asked["mono.ttf"]
	}, time.Second, 5*time.Millisecond, "the face of no layer, as a page's fonts.load asks before any layout")
}

func TestTextIsMeasuredAgainInAFaceASheetAddsLast(t *testing.T) {
	const mono = `@font-face { font-family: custom; src: url(mono.ttf); }`
	const wide = `@font-face { font-family: custom; src: url(wide.ttf); }`
	const both = wide + mono
	size := geom.V2(600, 200)

	files := map[string][]byte{"mono.ttf": gomono.TTF, "wide.ttf": goregular.TTF}
	held := func(url, _ string, _ ui.RequestModifiers) ([]byte, func() ([]byte, error)) { return files[url], nil }

	for _, c := range []struct{ name, before string }{
		{"a face the Document had before", mono},
		{"a new face", ""},
	} {
		d := usual.Document(ui.BrowserSheets(), ui.FetchFonts(held), css.CSS(`span { font: 20px custom; }`))
		line := html.Span(ui.Text("iiiiiiiiii"))
		d.Body().Append(html.Div(line))
		if c.before != "" {
			first := css.AddSheet(d, c.before)
			d.Layout(size)
			first.Remove()
		}
		css.AddSheet(d, wide)
		d.Layout(size)

		css.AddSheet(d, mono)
		d.LoadFonts([]string{"custom"}, 400, false, "i")
		d.Layout(size)

		assert.InDelta(t, widthIn(t, both, ""), d.BorderBox(line).W, 0.01, c.name)
	}
}
