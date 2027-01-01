package svg_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const square = `<path d="M0 0h16v16H0z"/>`

// drawnAs is the svg file the element is drawn as.
func drawnAs(t *testing.T, svg *ui.Node) string {
	t.Helper()
	address, ok := ui.PictureOf(svg)
	require.True(t, ok)
	text, err := url.PathUnescape(address)
	require.NoError(t, err)

	return text
}

func TestAnSvgElementTakesItsInkFromTheCascade(t *testing.T) {
	box := ui.Attr("viewBox", "0 0 16 16")
	for _, c := range []struct {
		name, sheet string
		args        []ui.Arg
		want        []string
	}{
		{
			name:  "a rule",
			sheet: `svg { fill: #00f; stroke: red; stroke-width: 2px; fill-opacity: 0.5; text-anchor: middle }`,
			want: []string{
				"fill: rgba(0,0,255,1)", "stroke: rgba(255,0,0,1)", "stroke-width: 2px", "fill-opacity: 0.5",
				"text-anchor: middle",
			},
		},
		{
			name: "how its lines are drawn",
			sheet: `svg { stroke-linecap: round; stroke-linejoin: bevel; stroke-miterlimit: 2; stroke-dasharray: 1em 5%, 2;
				stroke-dashoffset: -3; fill-rule: evenodd; clip-rule: evenodd; paint-order: markers stroke; font-size: 9px }`,
			want: []string{
				"stroke-linecap: round", "stroke-linejoin: bevel", "stroke-miterlimit: 2",
				"stroke-dasharray: 9px, 5%, 2px", "stroke-dashoffset: -3px",
				"fill-rule: evenodd", "clip-rule: evenodd", "paint-order: markers stroke",
			},
		},
		{name: "above the element", sheet: `div { fill: none; stroke: #0f0 }`,
			want: []string{"fill: none", "stroke: rgba(0,255,0,1)"}},
		{name: "a rule over the attribute", sheet: `svg { fill: #00f }`,
			args: []ui.Arg{ui.Attr("fill", "none")}, want: []string{"fill: rgba(0,0,255,1)"}},
		{name: "the attribute over what is inherited", sheet: `div { fill: #00f }`,
			args: []ui.Arg{ui.Attr("fill", "none")}, want: []string{"fill: none"}},
		{name: "its style over a rule", sheet: `svg { fill: #00f }`,
			args: []ui.Arg{css.Style("fill: red")}, want: []string{"fill: rgba(255,0,0,1)"}},
		{name: "a variable", sheet: `div { --ink: red } svg { fill: var(--ink) }`,
			want: []string{"fill: rgba(255,0,0,1)"}},
		{name: "currentcolor", sheet: `div { fill: currentcolor; color: red } svg { color: #00f }`,
			want: []string{"fill: currentColor", `color="rgba(0,0,255,1)"`}},
		{name: "a gradient of the picture", sheet: `svg { fill: url(#sky) red; stroke: url("#sea") none }`,
			want: []string{"fill: url(#sky) rgba(255,0,0,1)", "stroke: url(#sea) none"}},
		{name: "an address no picture can name", sheet: `svg { fill: url("#a)b") red; stroke: url("#a; opacity: 0") }`,
			args: []ui.Arg{css.Style("color: red")}, want: []string{"fill: rgba(255,0,0,1)", "stroke: none"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := usual.Document(css.CSS(c.sheet))
			icon := html.Svg(square, append([]ui.Arg{box}, c.args...)...)
			d.Body().Append(html.Div(icon))

			d.Layout(geom.V2(200, 200))

			file := drawnAs(t, icon)
			for _, want := range c.want {
				assert.Contains(t, file, want)
			}
			assert.Empty(t, d.Warnings())
		})
	}
}

func TestAnSvgElementWithNoInkGivenIsWrittenAsBefore(t *testing.T) {
	d := usual.Document()
	icon := html.Svg(square, ui.Attr("viewBox", "0 0 16 16"))
	d.Body().Append(icon)

	d.Layout(geom.V2(200, 200))

	assert.NotContains(t, drawnAs(t, icon), "style=")
}

func TestAnSvgElementFollowsAnInkThatChangesAboveIt(t *testing.T) {
	d := usual.Document(css.CSS(`.warm { fill: red }`))
	icon := html.Svg(square, ui.Attr("viewBox", "0 0 16 16"))
	link := html.Div(icon)
	d.Body().Append(link)
	d.Layout(geom.V2(200, 200))
	require.NotContains(t, drawnAs(t, icon), "fill:")

	link.AddClass("warm")
	d.Layout(geom.V2(200, 200))
	assert.Contains(t, drawnAs(t, icon), "fill: rgba(255,0,0,1)")

	link.RemoveClass("warm")
	d.Layout(geom.V2(200, 200))
	assert.NotContains(t, drawnAs(t, icon), "fill:")
}

// TestAPictureWithATextTakesTheElementsFont draws a text by the font of the page: a picture without
// one says nothing of it, so that icons alike stay one picture whatever their font.
func TestAPictureWithATextTakesTheElementsFont(t *testing.T) {
	d := usual.Document(css.CSS(`div { font: italic bold 22px monospace } .small { font-size: 9px }`))
	text := html.Svg(`<text x="4" y="20">icon</text>`)
	ruled := html.Svg(`<text x="4" y="20">icon</text>`, ui.Class("small"), ui.Attr("font-size", "30"))
	attributed := html.Svg(`<text x="4" y="20">icon</text>`, ui.Attr("font-size", "30"))
	icon := html.Svg(square)
	d.Body().Append(html.Div(text, ruled, attributed, icon))

	d.Layout(geom.V2(200, 200))

	for _, want := range []string{"font-size: 22px", "font-weight: 700", "font-style: italic", "font-family: monospace"} {
		assert.Contains(t, drawnAs(t, text), want)
	}
	assert.Contains(t, drawnAs(t, ruled), "font-size: 9px")
	assert.Contains(t, drawnAs(t, attributed), "font-size: 30px")
	assert.NotContains(t, drawnAs(t, icon), "font-")
}

// TestAnSvgElementFollowsItsAttributes changes the attribute a rule hides, then takes the rule
// away.
func TestAnSvgElementFollowsItsAttributes(t *testing.T) {
	d := usual.Document(css.CSS(`.ruled { fill: red }`))
	icon := html.Svg(square, ui.Attr("fill", "#00f"), ui.Class("ruled"))
	d.Body().Append(icon)
	d.Layout(geom.V2(200, 200))
	assert.Contains(t, drawnAs(t, icon), "fill: rgba(255,0,0,1)")

	icon.SetAttr("fill", "#0f0")
	icon.RemoveClass("ruled")
	d.Layout(geom.V2(200, 200))

	assert.Contains(t, drawnAs(t, icon), "fill: rgba(0,255,0,1)")
}

// TestNoValueTellsAPictureMoreThanItsOwnProperty puts what would end a declaration in the texts a
// value may hold: an address, and a family's name. An attribute beside the style is its own value.
func TestNoValueTellsAPictureMoreThanItsOwnProperty(t *testing.T) {
	const more = `; opacity: 0`
	d := usual.Document()
	picture := html.Svg(`<text x="4" y="20">icon</text>`,
		ui.Attr("fill", `url("#a`+more+`") red`),
		ui.Attr("stroke", `url("#a\3b opacity: 0")`),
		ui.Attr("font-family", `'a`+more+`', "b}", 'c\3b opacity: 0', Fine Face, monospace`),
	)
	d.Body().Append(picture)

	d.Layout(geom.V2(200, 200))

	_, style, found := strings.Cut(drawnAs(t, picture), `style="`)
	require.True(t, found)
	style, _, _ = strings.Cut(style, `"`)
	assert.NotContains(t, style, "opacity")
	assert.Contains(t, style, "font-family: Fine Face, monospace")
	assert.Contains(t, style, "fill: rgba(255,0,0,1)")
}
