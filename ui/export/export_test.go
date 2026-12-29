package export

import (
	"encoding/base64"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/color"
	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func written(t *testing.T, d *ui.Document, opts ...Option) string {
	var b strings.Builder
	require.NoError(t, Write(&b, d, opts...))
	return b.String()
}

func TestWritesTheTreeWithItsAttributes(t *testing.T) {
	d := usual.Document()
	d.Body().Append(html.Div(ui.ID("a"), ui.Class("x", "y"), embercss.Style("width: 10px"),
		html.P(ui.Text("1 < 2 & \"q\"")),
		html.Input(ui.Type("text"), ui.Value("v")),
	))
	got := written(t, d)
	assert.Contains(t, got,
		`<body><div id="a" class="x y" style="width: 10px"><p>1 &lt; 2 &amp; &#34;q&#34;</p>`+
			`<input type="text" value="v"></div></body>`)
	assert.NotContains(t, got, "</input>")
}

func TestAPlacedWindowKeepsItsPlaceInThePage(t *testing.T) {
	d := usual.Document()
	w := html.Dialog(embercss.Style("color: red; left: 1px"))
	d.Body().Append(w)

	d.PlaceWindow(w, geom.V2(90, 40))

	assert.Contains(t, written(t, d), `style="color: red; left: 1px; left: 90px; top: 40px"`)
}

func TestACarriageReturnIsWrittenAsAReference(t *testing.T) {
	d := usual.Document()
	d.Body().Append(html.Pre(ui.Text("a\rb\r\nc")))
	assert.Contains(t, written(t, d), "<pre>a&#13;b&#13;\nc</pre>",
		"a parser turns a carriage return it reads into a newline")
}

func TestWritesATablesCaptionAndFooter(t *testing.T) {
	d := usual.Document()
	d.Body().Append(html.Table(html.Caption(ui.Text("Scores")), html.Tbody(html.Tr(html.Td(ui.Text("12")))),
		html.Tfoot(html.Tr(html.Td(ui.Text("12"))))))
	assert.Contains(t, written(t, d),
		`<table><caption>Scores</caption><tbody><tr><td>12</td></tr></tbody><tfoot><tr><td>12</td></tr></tfoot></table>`)
}

func TestThePageCarriesItsFontsAndDefaults(t *testing.T) {
	got := written(t, usual.Document(), Head("<script>x</script>"))
	assert.Contains(t, got,
		`@font-face { font-family: "Go"; font-weight: 700; font-style: italic; src: url(data:font/ttf;base64,`)
	assert.Contains(t, got, `font-family: "Go Mono"`)
	assert.Contains(t, got, "box-sizing: border-box")
	assert.Contains(t, got, "::-webkit-scrollbar { width: 15px; height: 15px; }")
	assert.Less(t, strings.Index(got, "<script>x</script>"), strings.Index(got, "</head>"))
}

func TestOverlayScrollbarsAreWrittenTakingNoRoom(t *testing.T) {
	got := written(t, usual.Document(ui.OverlayScrollbars()))
	assert.Contains(t, got, "::-webkit-scrollbar { width: 0; height: 0; }")
	assert.NotContains(t, got, "15px; height: 15px")
}

func TestControlsAreWrittenAsTheyAreNow(t *testing.T) {
	d := usual.Document()
	name := html.Input(ui.Value("old"))
	solid := html.Input(ui.Type("checkbox"))
	shadow := html.Select(ui.Placeholder("cast (default)"), html.Option(ui.Text("cast")), html.Option(ui.Text("none")))
	shape := html.Select(html.Option(ui.Text("rectangle"), ui.Selected()), html.Option(ui.Text("ellipse")))
	d.Body().Append(name, solid, shadow, shape)
	d.SetValue(name, "Heron")
	d.SetChecked(solid, true)
	d.SetSelected(shape, 1)
	got := written(t, d)
	assert.Contains(t, got, `<input value="Heron">`)
	assert.Contains(t, got, `<input type="checkbox" checked="">`)
	assert.Contains(t, got,
		`<select style="color: #757575"><option value="" disabled selected hidden data-ember-implied="">`+
			`cast (default)</option><option>cast</option><option>none</option></select>`)
	assert.Contains(t, got, `<select><option>rectangle</option><option selected="">ellipse</option></select>`)
}

// selectArrowBase64 is the select's arrow as its default rule carries it, a
// 10×6 PNG in base64; the tests use the same picture for their own files.
const selectArrowBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAoAAAAGCAYAAAD68A/GAAAANElEQVR42mMIDQ39D8VJQMyAhp" +
	"Ng8gxICtEVJyHLYQhA+RhiWHVjs4UBl1XoTsHpeHTPAQD28V0F+1IY0AAAAABJRU5ErkJggg=="

// selectArrow is the arrow's PNG.
func selectArrow(t *testing.T) []byte {
	t.Helper()
	png, err := base64.StdEncoding.DecodeString(selectArrowBase64)
	require.NoError(t, err)

	return png
}

func TestImagesTravelInThePageAsDataURLs(t *testing.T) {
	png := selectArrow(t)
	fsys := fstest.MapFS{
		"ui/tool.css":      {Data: []byte(".panel { background-image: url(img/panel.png); }")},
		"ui/img/panel.png": {Data: png},
	}
	d := usual.Document(embercss.Stylesheet(fsys, "ui/tool.css"))
	d.Body().Append(html.Div(ui.Class("panel")))
	got := written(t, d)
	data := "url(data:image/png;base64," + base64.StdEncoding.EncodeToString(png) + ")"
	assert.Contains(t, got, ".panel { background-image: "+data)
	assert.Contains(t, got, "data:image/png;base64,"+selectArrowBase64, "the select's arrow, as its rule carries it")
	assert.Empty(t, d.Warnings())
}

func TestASelectShowingItsPlaceholderTakesThePlaceholderColour(t *testing.T) {
	d := usual.Document()
	d.Body().Append(html.Select(ui.Placeholder("cast (default)"), html.Option(ui.Text("cast"))),
		html.Select(ui.Placeholder("p"), html.Option(ui.Text("a"), ui.Selected())))
	got := written(t, d)
	assert.Contains(t, got,
		`<select style="color: #757575"><option value="" disabled selected hidden data-ember-implied="">`+
			`cast (default)</option>`)
	assert.Contains(t, got, `<select><option selected="">a</option></select>`)
}

func TestStatesTravelForChrome(t *testing.T) {
	sheet := "button:hover { color: #f00; } span:focus-visible, p:focus { color: #0f0; }"
	fsys := fstest.MapFS{"a.css": {Data: []byte(sheet)}}
	d := usual.Document(embercss.Stylesheet(fsys, "a.css"))
	b := html.Button(ui.Text("x"))
	d.Body().Append(b)
	dom.SetState(b, dom.Hover|dom.FocusVisible, true)
	got := written(t, d)
	assert.Contains(t, got, `<button data-ember-hover="" data-ember-focus-visible="">`)
	assert.Contains(t, got, `button:is(:hover, [data-ember-hover])`)
	assert.Contains(t, got, `:is(:focus-visible, [data-ember-focus-visible])`)
	assert.Contains(t, got, `:is(:focus, [data-ember-focus])`)
}

func TestTheTargetTheFocusWithinAndTheLanguageTravelForChrome(t *testing.T) {
	sheet := "form:focus-within p, :target { color: #f00; }"
	fsys := fstest.MapFS{"a.css": {Data: []byte(sheet)}}
	d := usual.Document(embercss.Stylesheet(fsys, "a.css"), ui.Language("fr-BE"))
	h := html.H2(ui.Text("x"))
	f := html.Form(h)
	d.Body().Append(f)
	d.SetTarget(h)
	dom.SetState(f, dom.FocusWithin, true)
	got := written(t, d)
	assert.Contains(t, got, `<form data-ember-focus-within="">`)
	assert.Contains(t, got, `<h2 data-ember-target="">`)
	assert.Contains(t, got, `form:is(:focus-within, [data-ember-focus-within]) p, :is(:target, [data-ember-target])`)
	assert.Contains(t, got, `<meta http-equiv="content-language" content="fr-BE">`)
}

func TestAnImgSourceTravelsAsADataURL(t *testing.T) {
	png := selectArrow(t)
	d := usual.Document(embercss.Stylesheet(fstest.MapFS{"s.css": {Data: []byte("")}, "tile.png": {Data: png}}, "s.css"))
	d.Body().Append(html.Img(ui.Attr("src", "tile.png")), html.Img(ui.Attr("src", "missing.png")))
	got := written(t, d)
	assert.Contains(t, got, `src="data:image/png;base64,`+base64.StdEncoding.EncodeToString(png)+`"`)
	assert.Contains(t, got, `src="missing.png"`, "an unknown source is kept as written")
}

func TestTheCandidatesOfASrcsetTravelAsDataURLs(t *testing.T) {
	png := selectArrow(t)
	d := usual.Document(embercss.Stylesheet(fstest.MapFS{"s.css": {Data: []byte("")}, "tile.png": {Data: png}}, "s.css"))
	d.Body().Append(html.Picture(
		html.Source(ui.Attr("srcset", "tile.png 2x, missing.png"), ui.Attr("media", "(min-width: 1px)")),
		html.Img(ui.Attr("srcset", "missing.png 100w, tile.png 200w"), ui.Attr("sizes", "50vw")),
	))
	got := written(t, d)
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	assert.Contains(t, got, `<picture><source srcset="`+data+` 2x, missing.png" media="(min-width: 1px)">`)
	assert.Contains(t, got, `<img srcset="missing.png 100w, `+data+` 200w" sizes="50vw">`)
}

func TestAnElementGivenAPressTakesTheFocusInChrome(t *testing.T) {
	tests := map[string]struct {
		pressed *ui.Node
		want    string
	}{
		"no tag of HTML's": {
			pressed: ui.Element("x-press", ui.Press()),
			want:    `<x-press tabindex="0">`,
		},
		"its own tab index": {
			pressed: ui.Element("x-press", ui.Press(), ui.Attr("tabindex", "-1")),
			want:    `<x-press tabindex="-1">`,
		},
		"disabled": {
			pressed: ui.Element("x-press", ui.Press(), ui.Disabled()),
			want:    `<x-press data-ember-disabled="" disabled="">`,
		},
		"a button": {
			pressed: html.Button(),
			want:    `<button>`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			d := usual.Document()
			d.Body().Append(tt.pressed)
			d.Layout(geom.V2(200, 100))

			assert.Contains(t, written(t, d), tt.want)
		})
	}
}

func TestAModalDialogOpensModalInChrome(t *testing.T) {
	d := usual.Document()
	modal, plain, over := html.Dialog(ui.Text("Delete?")), html.Dialog(ui.Text("Note")), html.Dialog(ui.Text("Sure?"))
	d.Body().Append(over, modal, plain)
	d.ShowModal(modal)
	d.ShowModal(over)
	d.Show(plain)
	got := written(t, d)
	assert.Less(t, layer(t, got, "Delete?"), layer(t, got, "Sure?"), "opened after, though first in the tree")
	assert.Contains(t, got, `<dialog open="">Note</dialog>`)
	assert.Contains(t, got, "dialog::backdrop")
	assert.NotContains(t, got, "rgba(0, 0, 0, 0.4)", "the user-agent sheet's backdrop, not one of export's own")
	assert.Contains(t, got, "@layer ember-user-agent {",
		"the user-agent sheet in a layer, so the page's rules win whatever their specificity, as over Chrome's own")
	assert.Contains(t, got, "d.showModal()")
}

func TestAModalShownAgainOpensOnTopInChrome(t *testing.T) {
	d := usual.Document()
	first, second := html.Dialog(ui.Text("first")), html.Dialog(ui.Text("second"))
	d.Body().Append(first, second)
	d.ShowModal(first)
	d.ShowModal(second)
	d.Close(first, "")
	d.ShowModal(first)
	got := written(t, d)
	assert.Greater(t, layer(t, got, "first"), layer(t, got, "second"), "closed and shown modal again, the highest")
}

// layer is the data-ember-modal value of the dialog holding text in page.
func layer(t *testing.T, page, text string) uint64 {
	t.Helper()
	re := regexp.MustCompile(`<dialog data-ember-modal="(\d+)">` + regexp.QuoteMeta(text) + `</dialog>`)
	m := re.FindStringSubmatch(page)
	require.NotNil(t, m, "a modal dialog holding %q", text)
	n, err := strconv.ParseUint(m[1], 10, 64)
	require.NoError(t, err)
	return n
}

func TestTruncateStartCutsTheStartInChrome(t *testing.T) {
	d := usual.Document()
	d.Body().Append(html.P(ui.Class("truncate-start"), ui.Text("/assets/"), html.Strong(ui.Text("crypt"))))
	got := written(t, d)
	assert.Contains(t, got,
		`<p class="truncate-start"><bdi dir="ltr" data-ember-implied="">/assets/<strong>crypt</strong></bdi></p>`,
		"its text kept left to right inside")
	assert.Contains(t, got, ".truncate-start { direction: rtl; text-align: left; }",
		"so Chrome's ellipsis takes the start")
}

// svgOf decodes the first base64 SVG in s.
func svgOf(t *testing.T, s string) string {
	const prefix = "data:image/svg+xml;base64,"
	i := strings.Index(s, prefix)
	require.GreaterOrEqual(t, i, 0, "an SVG in %s", s)
	rest := s[i+len(prefix):]
	raw, err := base64.StdEncoding.DecodeString(rest[:strings.IndexAny(rest, ")\"")])
	require.NoError(t, err)
	return string(raw)
}

func TestARangeIsDrawnForChromeAsEmbersConventionHasIt(t *testing.T) {
	d := usual.Document(embercss.Stylesheet(fstest.MapFS{"a.css": {Data: []byte(
		`input { width: 100px; height: 20px; background-color: #000000; color: #ffffff; ` +
			`accent-color: #ff0000; }`)}}, "a.css"))
	r := html.Input(ui.Type("range"), ui.Value("25"))
	d.Body().Append(r)
	d.Layout(geom.V2(400, 300))
	got := written(t, d)
	assert.Contains(t, got, ":where(input[type=\"range\"]:not([data-ember-bare])) { appearance: none")
	assert.Contains(t, got, "border-image-outset: 0 7px")
	svg := svgOf(t, got)
	assert.Contains(t, svg, `width="114" height="20"`, "the box and the thumb's overhang each side")
	assert.Contains(t, svg, `<rect x="7" y="7" width="100" height="6" rx="3" fill="#000000"`, "the track")
	assert.Contains(t, svg, `<rect x="7" y="7" width="25" height="6" rx="3" fill="#ff0000"`, "the fill to the value")
	assert.Contains(t, svg, `<circle cx="32" cy="10" r="7" fill="#ff0000"`, "the thumb on the value in the accent")

	dom.SetState(r, dom.Hover|dom.PartHover, true)
	hovered := computed.AccentShade(color.Hex("#ff0000"), computed.ShadeHovered, false).Hex()
	assert.Contains(t, svgOf(t, written(t, d)), `<circle cx="32" cy="10" r="7" fill="`+hovered+`"`,
		"hovered: the accent's hovered shade")

	dom.SetState(r, dom.Hover|dom.PartHover, false)
	embercss.SetStyle(r, "writing-mode: vertical-lr; direction: rtl; width: 20px; height: 100px")
	d.Layout(geom.V2(400, 300))
	got = written(t, d)
	assert.Contains(t, got, "border-image-outset: 7px 0")
	svg = svgOf(t, got)
	assert.Contains(t, svg, `width="20" height="114"`, "the thumb's overhang above and below")
	assert.Contains(t, svg, `<rect x="7" y="82" width="6" height="25"`, "filled up from the bottom")
	assert.Contains(t, svg, `<circle cx="10" cy="82" r="7"`)
}

func TestAProgressIsItsTrackAndAccentFillForChrome(t *testing.T) {
	d := usual.Document(embercss.Stylesheet(fstest.MapFS{"a.css": {Data: []byte(
		`progress { width: 200px; height: 8px; background-color: #000000; accent-color: #ff0000; }`)}}, "a.css"))
	d.Body().Append(html.Progress(ui.Attr("value", "30"), ui.Attr("max", "120")))
	d.Layout(geom.V2(400, 300))
	got := written(t, d)
	assert.Contains(t, got, ":where(progress:not([data-ember-bare]))::-webkit-progress-bar")
	assert.Contains(t, got, "no-repeat content-box", "a background, so its border still shows")
	svg := svgOf(t, got)
	assert.Contains(t, svg, `<rect x="0" y="0" width="200" height="8" fill="#000000"`)
	assert.Contains(t, svg, `<rect x="0" y="0" width="50" height="8" fill="#ff0000"`)
}

func TestAnElementDrawnAsAGaugeIsDrawnForChromeToo(t *testing.T) {
	d := usual.Document(embercss.Stylesheet(fstest.MapFS{"a.css": {Data: []byte(
		`x-gauge { display: block; appearance: auto; width: 100px; height: 20px; ` +
			`background-color: #000000; accent-color: #ff0000; }`)}}, "a.css"))
	volume := ui.Element("x-gauge", ui.Range(), ui.Value("25"))
	d.Body().Append(volume)
	d.Layout(geom.V2(400, 300))
	ranged := svgOf(t, written(t, d))
	assert.Contains(t, ranged, `<rect x="7" y="7" width="25" height="6" rx="3" fill="#ff0000"`, "the fill to the value")
	assert.Contains(t, ranged, `<circle cx="32" cy="10" r="7" fill="#ff0000"`, "the thumb")

	volume.Remove()
	d.Body().Append(ui.Element("x-gauge", ui.ShowProgress(), ui.Value("30"), ui.Attr("max", "120")))
	d.Layout(geom.V2(400, 300))
	assert.Contains(t, svgOf(t, written(t, d)), `<rect x="0" y="0" width="25" height="20" fill="#ff0000"`)
}

func TestAScrolledBoxScrollsTheSameInChrome(t *testing.T) {
	d := usual.Document()
	sc := html.Div(embercss.Style("height: 50px; overflow: auto"), html.Div(embercss.Style("height: 500px")))
	d.Body().Append(sc)
	dom.Data(sc).SetScroll(geom.V2(0, 137.5))
	got := written(t, d)
	assert.Contains(t, got, `data-ember-scroll="0 137.5"`)
	assert.Contains(t, got, "e.scrollTop = y")
}

func TestAScrollingViewportIsWrittenForChromeToScroll(t *testing.T) {
	d := usual.Document(ui.ScrollingViewport())
	d.Body().Append(html.Div(embercss.Style("height: 5000px")))
	dom.Data(d.HTML()).SetScroll(geom.V2(0, 420))
	got := written(t, d)
	assert.Contains(t, got, `<html data-ember-scroll="0 420" `+ScrollingViewport+`>`)
	assert.NotContains(t, got, "html::-webkit-scrollbar", "the page shows its bar")
	assert.Contains(t, got, "::-webkit-scrollbar { width: 15px; height: 15px; }")

	still := written(t, usual.Document())
	assert.Contains(t, still, "html::-webkit-scrollbar { display: none; }", "a window's Document shows none")
	assert.NotContains(t, still, ScrollingViewport)
}

type words map[string]string

func (m words) Tr(s string) string {
	if v, ok := m[s]; ok {
		return v
	}
	return s
}

func TestThePageCarriesWhatTheTranslatorSays(t *testing.T) {
	d := usual.Document(ui.WithTranslator(words{"Save": "Enregistrer", "Search": "Rechercher", "Pick": "Choisir"}))
	d.Body().Append(
		html.Button(ui.Text("Save")),
		html.P(ui.Attr("translate", "no"), ui.Text("Save")),
		html.Input(ui.Type("text"), ui.Attr("placeholder", "Search")),
		html.Input(ui.Type("text"), ui.Value("Save")),
		html.Select(ui.Attr("placeholder", "Pick"), html.Option(ui.Text("Save"))),
	)
	d.Layout(geom.V2(400, 300))
	got := written(t, d)
	assert.Contains(t, got, "<button>Enregistrer</button>")
	assert.Contains(t, got, `<p translate="no">Save</p>`)
	assert.Contains(t, got, `placeholder="Rechercher"`)
	assert.Contains(t, got, `value="Save"`)
	assert.Contains(t, got, `hidden data-ember-implied="">Choisir</option><option>Enregistrer</option>`)
}

func TestACanvasCarriesItsSnapshotToChrome(t *testing.T) {
	d := usual.Document()
	shot, bare := html.Canvas(nil, ui.Attr("width", "40")), html.Canvas(nil)
	d.Body().Append(shot, bare)
	got := written(t, d, Snapshots(func(n *ui.Node) ([]byte, bool) { return []byte("png"), n == shot }))
	assert.Contains(t, got,
		`<canvas width="40" data-ember-snapshot="data:image/png;base64,`+
			base64.StdEncoding.EncodeToString([]byte("png"))+`"></canvas>`)
	assert.Contains(t, got, `<canvas></canvas>`, "none without a snapshot")
	assert.Contains(t, got, "emberSnapshot", "and the script that draws them")
}

func TestACheckedRadioIsWrittenChecked(t *testing.T) {
	d := usual.Document()
	on, off := html.Input(ui.Type("radio"), ui.Attr("name", "mode"),
		ui.Attr("checked", "")), html.Input(ui.Type("radio"), ui.Attr("name", "mode"))
	d.Body().Append(on, off)
	got := written(t, d)
	assert.Contains(t, got, `<input type="radio" name="mode" checked="">`)
	assert.Contains(t, got, `<input type="radio" name="mode">`)
}

func TestMediaRulesTravelForChromeToAnswer(t *testing.T) {
	d := usual.Document(embercss.CSS(`p { color: #100; } @media (max-width: 600px) { p { color: #200; colour: red; } }`))
	got := written(t, d)
	assert.Contains(t, got, "p { color: #100; }\n@media (max-width: 600px) { p { color: #200; } }\n")
}

func TestASheetWrittenInGoTravelsAmongTheTextOnes(t *testing.T) {
	inGo := style.Sheet("mine", style.Rule(selector.Class("play"), style.Width(style.Px(20))))
	d := usual.Document(
		embercss.CSS(".play { width: 10px }"),
		ui.Styles(inGo),
		embercss.CSS(".play { width: 30px }"),
	)

	got := written(t, d)

	first := strings.Index(got, ".play { width: 10px; }")
	second := strings.Index(got, ".play { width: 20px; }")
	third := strings.Index(got, ".play { width: 30px; }")
	require.Positive(t, first)
	assert.Greater(t, second, first)
	assert.Greater(t, third, second)
}

func TestTheFramesOfASheetWrittenInGoTravel(t *testing.T) {
	mine := style.Keyframes("mine", style.Frame(0.5, style.Width(style.Px(20))))
	base := style.Keyframes("base", style.Frame(1, style.Width(style.Px(30))))
	d := usual.Document(
		ui.Defaults(style.Sheet("base").WithKeyframes(base)),
		ui.Styles(style.Sheet("mine").WithKeyframes(mine)),
	)

	got := written(t, d)

	assert.Contains(t, got, "@keyframes base { 100% { width: 30px; } }")
	assert.Contains(t, got, "@keyframes mine { 50% { width: 20px; } }")
}

func TestAScrollbarPartsStatesAreLeftToChromesPointer(t *testing.T) {
	got := written(t, usual.Document(embercss.CSS(".s::-webkit-scrollbar-thumb:vertical:hover { color: red }\n"+
		".s:hover::-webkit-scrollbar-thumb:active, .t:active { color: blue }")))
	assert.Contains(t, got, ".s::-webkit-scrollbar-thumb:vertical:hover {")
	assert.Contains(t, got, ".s:is(:hover, [data-ember-hover])::-webkit-scrollbar-thumb:active, "+
		".t:is(:active, [data-ember-active])")
}

func TestABrowsersSheetTravelsAsItWasWritten(t *testing.T) {
	site := `@layer base { p { -webkit-transform: rotate(3deg); -moz-transform: none; width: 100px } }
@supports (display: grid) { p:hover { color: red } }`
	d := usual.Document(ui.BrowserSheets(), embercss.CSS(site))
	got := written(t, d)
	assert.Contains(t, got, "@layer base { p { -webkit-transform: rotate(3deg); -moz-transform: none; width: 100px } }",
		"Chrome reads the sheet itself, not what ui made of it")
	assert.Contains(t, got, "p:is(:hover, [data-ember-hover]) { color: red }", "states still travel")
	agent := got[strings.Index(got, "@layer ember-user-agent {"):strings.Index(got, ".truncate-start")]
	assert.Contains(t, agent, "* { box-sizing: border-box; }")
	assert.Contains(t, agent, "* { box-sizing: content-box; }\nbutton, select, table,",
		"the user-agent layer ends as a browser's own sheet")
	assert.NotContains(t, written(t, usual.Document(embercss.CSS(site))), "box-sizing: content-box")
}

func TestASheetsURLsTravelFromItsAddress(t *testing.T) {
	d := usual.Document(ui.BrowserSheets(),
		embercss.CSS(`p { background-image: url(../img/wall.png); }`, ui.From("https://cdn.test/site/css/main.css")),
		embercss.CSS(`a { background-image: url("door.png"); }`, ui.From("https://cdn.test/site/css/main.css")))
	got := written(t, d)
	assert.Contains(t, got, "url(https://cdn.test/site/img/wall.png)")
	assert.Contains(t, got, "url(https://cdn.test/site/css/door.png)")
}

func TestColumnsTravelForChromeToLayOut(t *testing.T) {
	d := usual.Document(embercss.CSS(`
.m { columns: 2 120px; column-gap: 2em; column-rule: 1px solid #888; column-fill: auto; }
p { break-inside: avoid; orphans: 3; widows: 3; page-break-inside: avoid; break-before: column; }`))
	d.Body().Append(html.Div(embercss.Style("column-count: 3")))
	got := written(t, d)
	assert.Contains(t, got,
		".m { columns: 2 120px; column-gap: 2em; column-rule: 1px solid #888; column-fill: auto; }")
	assert.Contains(t, got, "p { break-inside: avoid; orphans: 3; widows: 3; break-inside: avoid; break-before: column; }",
		"the old page-break-inside under its name of today")
	assert.Contains(t, got, `<div style="column-count: 3">`)
}

func TestPseudoElementRulesTravelAsWritten(t *testing.T) {
	d := usual.Document(embercss.CSS(`li:nth-child(2)::before { content: counter(n) " " attr(title); }
li::marker { color: red; }`))
	d.Body().Append(html.Ul(html.Li(ui.Text("a")), html.Li(ui.Text("b"))))
	got := written(t, d)
	assert.Contains(t, got, `li:nth-child(2)::before { content: counter(n) " " attr(title); }`)
	assert.Contains(t, got, "li::marker { color: red; }")
	assert.Contains(t, got, "::before, ::after { box-sizing: border-box; }")
	assert.Contains(t, got, "<ul><li>a</li><li>b</li></ul>", "generated boxes are Chrome's to make")
	assert.NotContains(t, written(t, usual.Document(ui.BrowserSheets())), "::before, ::after { box-sizing")
}

func TestTheSelectionTravelsForChromeToSelect(t *testing.T) {
	d := usual.Document(embercss.CSS("body { user-select: text; }"))
	first := html.P(ui.Text("one "), ui.Text("twó three"), html.B(ui.Text("bold")), ui.Text("after"))
	second := html.P(ui.Text("second"))
	d.Body().Append(first, second)
	assert.NotContains(t, written(t, d), "data-ember-anchor", "nothing selected, nothing written")

	d.Select(ui.Position{Node: first.Children()[1], Offset: 5}, ui.Position{Node: first.Children()[3], Offset: 2})
	got := written(t, d)
	assert.Contains(t, got, `<p data-ember-anchor="0 9" data-ember-focus="2 2">`,
		"text nodes side by side are one in Chrome, and its offsets count from that one's start")
	assert.Contains(t, got, "getSelection().setBaseAndExtent")

	d.Select(ui.Position{Node: second.Children()[0], Offset: 3}, ui.Position{Node: first.Children()[0], Offset: 1})
	got = written(t, d)
	assert.Contains(t, got, `<p data-ember-focus="0 1">`)
	assert.Contains(t, got, `<p data-ember-anchor="0 3">`, "backwards as it was made")
}

func TestAPageRegistersTheVariablesOfGoItNames(t *testing.T) {
	gap := style.Custom("gap", style.Px(12))
	tone := style.Custom("tone", style.Hex("#ffce76"))
	style.Custom("unused", style.Px(1))
	d := ui.NewDocument(ui.Defaults(
		style.Sheet("test", style.Rule(selector.Class("box"), style.Width(style.Var(gap)))),
	))
	d.Body().Append(html.Div(
		ui.Class("box"),
		ui.Styled(
			style.Set(gap, style.Em(2)),
			style.Set(tone, style.CurrentColor),
			style.Color(style.Var(tone)),
		),
	))

	got := written(t, d)

	assert.Contains(t, got, `CSS.registerProperty({"inherits":true,"initialValue":"12px","name":"--gap",`)
	assert.Contains(t, got, `"initialValue":"rgb(255, 206, 118)","name":"--tone"`)
	assert.Contains(t, got, `style="--gap: 2em; --tone: currentcolor; color: var(--tone)"`)
	assert.NotContains(t, got, "--unused")
}

// A function of a variable is written with var() where the variable stands, so the page
// follows it as the Document does.
func TestAPageHoldsAValueMadeOfAVariable(t *testing.T) {
	gap := style.Custom("gap", style.Px(12))
	tone := style.Custom("tone", style.Hex("#ffce76"))
	d := ui.NewDocument(ui.Defaults(
		style.Sheet("test", style.Rule(selector.Class("box"),
			style.Width(style.VarInto(gap, func(size style.Size) style.Size {
				return style.Sum(style.Percent(100), size, style.Px(-8))
			})),
			style.Height(style.Sum(style.Px(10), style.Px(-40))),
			style.BorderTopLeftRadius(style.VarInto(gap, func(size style.Size) style.Size { return size })),
			style.BoxShadow(style.VarInto(tone, func(colour style.AnyColor) []style.Shadow {
				return []style.Shadow{{Spread: style.Px(3), Color: colour, Inset: true}}
			})),
			style.GridTemplateColumns(style.VarInto(gap, func(size style.Size) style.TrackList {
				return style.Tracks(style.MinMax(size, style.TrackOf(style.MaxContent)), style.Fr(1))
			})),
		)),
	))
	d.Body().Append(html.Div(ui.Class("box")))

	got := written(t, d)

	assert.Contains(t, got, "width: calc(100% - 8px + var(--gap));")
	assert.Contains(t, got, "height: calc(-30px);")
	assert.Contains(t, got, "border-top-left-radius: var(--gap);")
	assert.Contains(t, got, "box-shadow: var(--tone) 0px 0px 0px 3px inset;")
	assert.Contains(t, got, "grid-template-columns: minmax(var(--gap), max-content) 1fr;")
}

func TestAPageHoldsAGlowInAVariablesColour(t *testing.T) {
	d := usual.Document(kit.Theme())
	lit := kit.Glow(style.Var(kit.AccentColor), 18)
	twice := style.Into(
		style.VarInto(kit.AccentColor, func(c style.AnyColor) style.AnyColor { return c }),
		func(c style.AnyColor) []style.Shadow { return []style.Shadow{{Blur: style.Px(2), Color: c}} },
	)
	d.Body().Append(
		kit.Panel(lit),
		kit.Panel(ui.Styled(style.BoxShadow(twice))),
	)

	got := written(t, d)

	assert.Contains(t, got, `style="box-shadow: var(--accent-color) 0px 0px 12px 4px"`)
	assert.Contains(t, got, `style="box-shadow: var(--accent-color) 0px 0px 2px"`)
}

// ofPage is an element of HTML as a program that reads web pages makes it.
func ofPage(name string, args ...ui.Arg) *ui.Node {
	n := dom.NewElementNS("http://www.w3.org/1999/xhtml", name)
	for _, a := range args {
		a.Apply(n)
	}

	return n
}

func TestAnElementNeverDrawnIsWrittenAsOneThatDoesNothing(t *testing.T) {
	d := usual.Document()
	code := ui.Text(`a < b; "<!--<script></script>"`)
	d.Body().Append(ofPage("script", ui.Class("ad"), ui.Attr("src", "ad.js"), code))

	d.Body().Append(
		ofPage("link", ui.Attr("rel", "stylesheet"), ui.Attr("href", "a.css")),
		ofPage("meta", ui.Attr("http-equiv", "refresh"), ui.Attr("content", "0")),
		ofPage("title", ui.Text("a <b>")),
	)

	got := written(t, d)

	assert.Contains(t, got, `<link rel="" rel="stylesheet" href="a.css">`)
	assert.Contains(t, got, `<meta http-equiv="" name="" http-equiv="refresh" content="0">`)
	assert.Contains(t, got, `<title>a &lt;b&gt;</title>`)
	assert.Contains(t, got, `<script type="text/plain" class="ad" src="ad.js">a < b; "<\!--<script><\/script>"</script>`)
}
