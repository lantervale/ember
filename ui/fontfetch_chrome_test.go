//go:build chrome

package ui_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/colourfont/colourtest"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/internal/varfont/varfonttest"
	"github.com/lantervale/ember/ui"
)

// foundry is a font fetcher answering from the fixtures of the WOFF
// readers and Go's fonts.
func foundry(t *testing.T) ui.FontFetcher {
	t.Helper()
	files := map[string][]byte{"heavy.ttf": gobold.TTF, "mono.ttf": gomono.TTF, "weighty.ttf": varfonttest.Weighty(),
		"weighty-phantom.ttf": varfonttest.Build(varfonttest.Options{NoHVAR: true}),
		"weighty-layout.ttf":  varfonttest.Build(varfonttest.Options{Layout: true}),
		"layered.ttf":         colourtest.COLRv0(), "painted.ttf": colourtest.COLRv1(), "struck.ttf": colourtest.Sbix(true),
		"bitmapped.ttf": colourtest.CBDT(true), "drawn.ttf": colourtest.SVG(true),
		"bold-mono.ttc": colourtest.Collection(gobold.TTF, gomono.TTF)}
	for _, name := range []string{"go-regular-latin.woff2", "go-regular-latin.woff", "go-icons.woff2"} {
		b, err := os.ReadFile(filepath.Join("internal", "woff", "testdata", name))
		require.NoError(t, err)
		files[name] = b
	}
	kerned, err := os.ReadFile(filepath.Join("..", "internal", "draw", "testdata", "go-kerned.ttf"))
	require.NoError(t, err)
	files["kerned.ttf"] = kerned
	featured, err := os.ReadFile(filepath.Join("..", "internal", "shape", "testdata", "go-features.ttf"))
	require.NoError(t, err)
	files["features.ttf"] = featured
	files["features-variable.ttf"] = varfonttest.Build(varfonttest.Options{Source: featured})
	arabic, err := os.ReadFile(filepath.Join("..", "internal", "shape", "testdata", "go-arabic.ttf"))
	require.NoError(t, err)
	files["arabic.ttf"] = arabic
	devanagari, err := os.ReadFile(filepath.Join("..", "internal", "shape", "testdata", "noto-devanagari.ttf"))
	require.NoError(t, err)
	files["devanagari.ttf"] = devanagari
	for served, name := range map[string]string{"thai.ttf": "noto-thai.ttf", "lao.ttf": "noto-lao.ttf",
		"hangul.ttf": "noto-hangul.ttf", "hebrew.ttf": "noto-hebrew.ttf", "old-thai.ttf": "go-thai.ttf",
		"old-hebrew.ttf": "go-hebrew.ttf", "old-arabic.ttf": "go-old-arabic.ttf", "spaced.ttf": "go-spaced.ttf"} {
		b, rerr := os.ReadFile(filepath.Join("..", "internal", "shape", "testdata", name))
		require.NoError(t, rerr)
		files[served] = b
	}

	return usual.NoneHeld(func(url, _ string) ([]byte, error) {
		if b, ok := files[url]; ok {
			return b, nil
		}

		return nil, errors.New("404 Not Found")
	})
}

// landed lays d out until the fonts its text needs have landed, so
// Chrome is given them with the page.
func landed(t *testing.T, d *ui.Document, size geom.Vec2) {
	t.Helper()
	d.Layout(size)
	require.Eventually(t, func() bool {
		d.Layout(size)
		return d.FontsLoading() == 0
	}, 5*time.Second, 5*time.Millisecond, "the page's fonts never landed")
	d.Layout(size)
}

const fetchedProse = "A page's own font, fetched while the page shows, wraps its lines where Chrome " +
	"wraps them with the same file: every word is measured in it, and kerned by it."

func TestAFetchedWebFontWrapsAndMeasuresAsInChrome(t *testing.T) {
	d := usual.Document(ui.FetchFonts(foundry(t)), css.CSS(`
@font-face { font-family: Packed2; src: url(go-regular-latin.eot), url(go-regular-latin.woff2) format("woff2"); }
@font-face { font-family: Packed; src: url(go-regular-latin.woff) format("woff"); }
@font-face { font-family: Heavy; src: url(heavy.ttf); font-weight: 400; }
p { margin: 0 0 8px; width: 260px; }
.woff2 { font: 15px/1.4 Packed2, monospace; }
.woff { font: 13px Packed, monospace; width: 180px; }
.heavy { font: 17px Heavy, monospace; }
span { display: inline-block; }`))
	d.Body().Append(
		html.P(ui.Class("woff2"), ui.Text(fetchedProse)),
		html.P(ui.Class("woff"), ui.Text(fetchedProse)),
		html.P(ui.Class("heavy"), ui.Text(fetchedProse)),
		html.Div(html.Span(ui.Class("woff2"), ui.Text("AVATAR Type, kerned"))),
		html.Div(html.Span(ui.Class("woff"), ui.Text("AVATAR Type, kerned"))),
		html.Div(html.Span(ui.Class("heavy"), ui.Text("AVATAR Type, kerned"))),
	)
	size := geom.V2(600, 700)
	landed(t, d, size)
	r := uichrome.Match(t, d, size)
	assert.Empty(t, d.Warnings())
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

func TestACharacterAFetchedFontLacksIsTheNextFamilysAsInChrome(t *testing.T) {
	d := usual.Document(ui.FetchFonts(foundry(t)), css.CSS(`
@font-face { font-family: Latin; src: url(go-regular-latin.woff2); }
@font-face { font-family: Split; src: url(mono.ttf); unicode-range: U+30-39; }
@font-face { font-family: Split; src: url(heavy.ttf); unicode-range: U+41-5A, U+61-7A; }
span { display: inline-block; font-size: 18px; }
.latin { font-family: Latin, Go; }
.split { font-family: Split, Go; }`))
	d.Body().Append(
		html.Div(html.Span(ui.Class("latin"), ui.Text("Latin, then Ωμέγα and Привет"))),
		html.Div(html.Span(ui.Class("split"), ui.Text("Letters 0123456789, the rest: (regular)"))),
	)
	size := geom.V2(600, 300)
	landed(t, d, size)
	r := uichrome.Match(t, d, size)
	assert.Empty(t, d.Warnings())
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

func TestAnIconFontsGlyphInThePrivateUseAreaIsSizedAsInChrome(t *testing.T) {
	d := usual.Document(ui.FetchFonts(foundry(t)), css.CSS(`
@font-face { font-family: Icons; src: url(go-icons.woff2) format("woff2"); font-display: block; }
.icon { display: inline-block; font: normal 24px/1 Icons; }
.search::before { content: "\f002"; }
.home::before { content: "\f015"; }
.at::before { content: "\e900"; }
button { font-size: 14px; }`))
	d.Body().Append(
		html.Div(html.I(ui.Class("icon", "search")), html.I(ui.Class("icon", "home")), html.I(ui.Class("icon", "at"))),
		html.Div(html.Button(html.I(ui.Class("icon", "search")), ui.Text(" Search"))),
	)
	size := geom.V2(400, 300)
	landed(t, d, size)
	r := uichrome.Match(t, d, size)
	assert.Empty(t, d.Warnings())
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

func TestAFetchedFontKernedByGPOSIsMeasuredAsInChrome(t *testing.T) {
	d := usual.Document(ui.FetchFonts(foundry(t)), css.CSS(`
@font-face { font-family: Kerned; src: url(kerned.ttf); }
span { display: inline-block; font: 40px Kerned, monospace; }`))
	d.Body().Append(
		html.Div(html.Span(ui.ID("kerned"), ui.Text("AVAVAV"))),
		html.Div(html.Span(ui.ID("plain"), ui.Text("VAVAVA"))),
		html.Div(html.Span(ui.Text("A")), html.Span(ui.Text("V"))),
	)
	size := geom.V2(600, 300)
	landed(t, d, size)
	r := uichrome.Match(t, d, size)
	assert.Empty(t, d.Warnings())
	assert.InDelta(t, d.BorderBox(d.ByID("plain")).W-200.0/2048*40, d.BorderBox(d.ByID("kerned")).W, 0.01,
		"one more pair than the other, 200 units of 2048 closer")
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
