package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
)

const inspectedSheet = `:root { --accent: #336699; }
body { margin: 0; color: #222222; font-size: 20px; }
.card { padding: 1em; color: var(--accent); border: 2px solid red; }
@media (min-width: 100px) {
  #one { color: green; margin: 4px 8px; }
}
@media (min-width: 5000px) {
  #one { color: blue; }
}
div { display: flex; color: black; }
#one { padding-left: 3px !important; }`

func inspected(t *testing.T) (*ui.Document, *ui.Node, *ui.Node) {
	t.Helper()
	inner := ui.Span(ui.Text("text"))
	one := ui.Div(ui.ID("one"), ui.Class("card"), embercss.Style("width: 100px; padding-left: 9px"), inner)
	win := platform.NewWindow(platform.Size(640, 360))
	doc := usual.Document(embercss.CSS(inspectedSheet))
	doc.Body().Append(one)
	win.Add(doc)
	ember.New().AddEntities(win).RunFrames(2)
	require.Empty(t, doc.Warnings())
	return doc, one, inner
}

func matchNamed(matches []css.Match, selector string) *css.Match {
	for i := range matches {
		if matches[i].Selector == selector {
			return &matches[i]
		}
	}
	return nil
}

func declared(m *css.Match, name string) *css.MatchedDeclaration {
	for i := range m.Declarations {
		if m.Declarations[i].Name == name {
			return &m.Declarations[i]
		}
	}
	return nil
}

func TestMatchedRulesAreTheRulesOfAnElementTheStrongestFirst(t *testing.T) {
	doc, one, _ := inspected(t)
	matches := embercss.MatchedRules(doc, one)
	require.NotEmpty(t, matches)

	var selectors []string
	for _, m := range matches {
		if m.Origin != css.Agent {
			selectors = append(selectors, m.Selector)
		}
	}
	assert.Equal(t, []string{"#one", "", "#one", ".card", "div"}, selectors,
		"the important one, the style attribute, then by specificity; a rule whose @media is off is no match")

	inline := matches[1]
	assert.Equal(t, css.Inline, inline.Origin)
	assert.Nil(t, inline.Sheet)
	assert.Equal(t, "100px", declared(&inline, "width").Value)
	assert.True(t, declared(&inline, "padding-left").Overridden, "an !important declaration wins over the style attribute")

	important := matches[0]
	assert.True(t, declared(&important, "padding-left").Important)
	assert.False(t, declared(&important, "padding-left").Overridden)
	assert.Equal(t, 11, important.Pos.Line, "where its rule opens in its sheet")
	assert.Same(t, doc.Sheets()[0], important.Sheet)

	media := matches[2]
	assert.Equal(t, []string{"(min-width: 100px)"}, media.Media)
	assert.False(t, declared(&media, "color").Overridden)
	assert.False(t, declared(&media, "margin").Overridden)

	card := matchNamed(matches, ".card")
	assert.True(t, declared(card, "color").Overridden, "a more specific rule sets the colour")
	assert.False(t, declared(card, "padding").Overridden, "a shorthand stands while one of its longhands does")
	assert.Equal(t, "var(--accent)", declared(card, "color").Value, "as written")

	plain := matchNamed(matches, "div")
	assert.Empty(t, plain.Layer)
	assert.False(t, declared(plain, "display").Overridden)
	assert.True(t, declared(plain, "color").Overridden)

	agent := matches[len(matches)-1]
	assert.Equal(t, css.Agent, agent.Origin, "ember's own sheet is the weakest")
}

func TestMatchedRulesNameTheLayerOfARule(t *testing.T) {
	box := ui.Div(ui.ID("box"))
	l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(),
		embercss.CSS("@layer base { #box { color: red; } }\n@layer { #box { color: blue; } }\ndiv { color: green; }")}, box)
	var layers []string
	var lost []bool
	for _, m := range embercss.MatchedRules(l.doc, box) {
		if m.Origin == css.Author {
			layers = append(layers, m.Layer)
			lost = append(lost, m.Declarations[0].Overridden)
		}
	}
	assert.Equal(t, []string{"", "", "base"}, layers, "no layer wins over any, a later layer over an earlier one")
	assert.Equal(t, []bool{false, true, true}, lost)
}

func TestMatchedRulesGiveWhatAnAttributeStandsFor(t *testing.T) {
	cell := ui.Td(ui.Attr("bgcolor", "red"), ui.Attr("background", "a.png"), ui.Attr("width", "40"))
	l := liveDocWith(t, []ui.DocumentOption{embercss.CSS("td { background-color: blue }")},
		ui.Table(ui.Tbody(ui.Tr(cell))))

	var hinted []css.Match
	for _, m := range embercss.MatchedRules(l.doc, cell) {
		if m.Origin == css.Hint {
			hinted = append(hinted, m)
		}
	}
	require.Len(t, hinted, 1, "all the attributes are one match")

	hint := hinted[0]
	assert.Empty(t, hint.Layer)
	assert.Empty(t, hint.Media)
	assert.Equal(t, "rgb(255, 0, 0)", declared(&hint, "background-color").Value, "a typed value has its text")
	assert.True(t, declared(&hint, "background-color").Overridden)
	assert.Equal(t, `url("a.png")`, declared(&hint, "background-image").Value)
	assert.False(t, declared(&hint, "background-image").Overridden)
	assert.Equal(t, "40px", declared(&hint, "width").Value)
}

func TestMatchedRulesOfWhatHasNoneAreEmpty(t *testing.T) {
	doc, _, inner := inspected(t)
	assert.Empty(t, embercss.MatchedRules(doc, inner.Children()[0]), "a text node matches no rule")
	assert.Empty(t, embercss.MatchedRules(doc, ui.Div()), "nor an element outside the Document")
	assert.Empty(t, embercss.MatchedRules(doc, nil))
	for _, m := range embercss.MatchedRules(doc, inner) {
		assert.Equal(t, css.Agent, m.Origin, "a span has only the agent's rules here: %s", m.Selector)
	}
}

func valueOf(props []css.Property, name string) (css.Property, bool) {
	for _, p := range props {
		if p.Name == name {
			return p, true
		}
	}
	return css.Property{}, false
}

func TestComputedStyleIsEveryLonghandAfterTheCascade(t *testing.T) {
	doc, one, inner := inspected(t)
	props := embercss.ComputedStyle(doc, one)
	require.NotEmpty(t, props)
	for i := 1; i < len(props); i++ {
		if props[i].Name[:2] != "--" && props[i-1].Name[:2] != "--" {
			assert.Less(t, props[i-1].Name, props[i].Name, "by name")
		}
	}
	want := map[string]string{
		"color":            "#008000",
		"display":          "flex",
		"width":            "100px",
		"padding-left":     "3px",
		"padding-top":      "20px",
		"margin-top":       "4px",
		"margin-right":     "8px",
		"border-top-width": "2px",
		"border-top-color": "#ff0000",
		"font-size":        "20px",
		"position":         "static",
		"--accent":         "#336699",
	}
	for name, value := range want {
		p, ok := valueOf(props, name)
		assert.True(t, ok, name)
		assert.Equal(t, value, p.Value, name)
	}
	size, _ := valueOf(props, "font-size")
	assert.True(t, size.Declared, "inherited from a declaration")
	position, _ := valueOf(props, "position")
	assert.False(t, position.Declared, "the initial value")

	child := embercss.ComputedStyle(doc, inner)
	colour, _ := valueOf(child, "color")
	assert.Equal(t, "#008000", colour.Value, "inherited")
	padding, _ := valueOf(child, "padding-left")
	assert.Equal(t, "0px", padding.Value, "padding is not")

	assert.Empty(t, embercss.ComputedStyle(doc, ui.Div()), "an element outside the Document has none")
}

func TestComputedValueIsOnePropertyOfComputedStyle(t *testing.T) {
	doc, one, inner := inspected(t)
	for _, n := range []*ui.Node{one, inner, doc.Body()} {
		for _, p := range embercss.ComputedStyle(doc, n) {
			got, ok := embercss.ComputedValue(doc, n, p.Name)
			assert.True(t, ok, p.Name)
			assert.Equal(t, p.Value, got, p.Name)
		}
	}
	_, ok := embercss.ComputedValue(doc, one, "no-such-property")
	assert.False(t, ok)
	_, ok = embercss.ComputedValue(doc, ui.Div(), "display")
	assert.False(t, ok)
}

func TestTheComputedValueBeforeLayoutKeepsWhatLayoutWouldResolve(t *testing.T) {
	anchor := ui.Div(embercss.Style("anchor-name: --a; width: 50px; height: 50px"))
	placed := ui.Div(embercss.Style("position: absolute; position-anchor: --a; position-area: bottom; width: 20px"))
	moved := ui.Div(embercss.Style("width: 200px; height: 100px; margin-left: 10%; transform: translate(50%, 10%)"))
	d := usual.Document()
	d.Body().Append(anchor, placed, moved)
	d.Layout(geom.V2(800, 600))

	transform, _ := embercss.ComputedValueBeforeLayout(d, moved, "transform")
	margin, _ := embercss.ComputedValueBeforeLayout(d, moved, "margin-left")
	top, _ := embercss.ComputedValueBeforeLayout(d, placed, "top")
	resolved, _ := embercss.ComputedValue(d, moved, "transform")

	assert.Equal(t, "translate(50%, 10%)", transform)
	assert.Equal(t, "10%", margin)
	assert.Equal(t, "auto", top)
	assert.Equal(t, "matrix(1, 0, 0, 1, 100, 10)", resolved, "ComputedValue resolves it")
}

func TestTheComputedValueBeforeLayoutOfWhatIsNoPropertyIsFalse(t *testing.T) {
	doc, one, _ := inspected(t)

	_, named := embercss.ComputedValueBeforeLayout(doc, one, "no-such-property")
	_, styled := embercss.ComputedValueBeforeLayout(doc, ui.Div(), "display")

	assert.False(t, named)
	assert.False(t, styled)
}

func TestAVendorsNameOfAPropertyReadsThePlainOnesComputedValue(t *testing.T) {
	box := ui.Div(embercss.Style("appearance: none"))
	d := usual.Document(ui.BrowserSheets())
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	plain, _ := embercss.ComputedValue(d, box, "appearance")
	prefixed, ok := embercss.ComputedValue(d, box, "-webkit-appearance")

	assert.True(t, ok)
	assert.Equal(t, plain, prefixed)
	_, ok = embercss.ComputedValue(d, box, "-webkit-no-such-property")
	assert.False(t, ok)
}

func TestBoxesOfAreAnElementsFourBoxes(t *testing.T) {
	doc, one, _ := inspected(t)
	boxes, ok := doc.BoxesOf(one)
	require.True(t, ok)
	content, _ := doc.BoxOf(one)
	assert.Equal(t, content, boxes.Content, "the content box is BoxOf's")
	assert.Equal(t, geom.Rect{X: 8, Y: 4, W: 100, H: boxes.Border.H}, boxes.Border, "inside its margin")
	assert.Equal(t, geom.Rect{X: 10, Y: 6, W: 96, H: boxes.Border.H - 4}, boxes.Padding, "inside its border")
	assert.Equal(t, geom.Rect{X: 0, Y: 0, W: 116, H: boxes.Border.H + 8}, boxes.Margin)
	assert.InDelta(t, 13, boxes.Content.X, 0.01, "past the important padding")

	_, ok = doc.BoxesOf(ui.Div())
	assert.False(t, ok, "an element outside the Document has no box")
}

func TestBoxesOfTellWhatScrollsInThePaddingBox(t *testing.T) {
	inner := ui.Div(embercss.Style("margin: -100px; width: 300px; height: 300px"))
	framed := "width: 80px; height: 80px; padding: 1px 4px 8px 16px; " +
		"border: solid; border-width: 1px 50px 40px 4px; overflow: hidden"
	wrapper := ui.Div(embercss.Style(framed), inner)
	scrolled := ui.Div(embercss.Style("width: 80px; height: 80px; overflow: scroll"))
	d := usual.Document(ui.BrowserSheets())
	d.Body().Append(wrapper, scrolled)
	d.Layout(geom.V2(800, 600))

	boxes, ok := d.BoxesOf(wrapper)
	require.True(t, ok)
	assert.Equal(t, geom.V2(216, 201), boxes.Scrollable, "the child's end past its padding box, and the end padding")
	assert.Equal(t, geom.Vec2{}, boxes.Scrollbar, "overflow: hidden has no scrollbar")

	boxes, ok = d.BoxesOf(scrolled)
	require.True(t, ok)
	assert.Positive(t, boxes.Scrollbar.X, "overflow: scroll's vertical scrollbar")
	assert.Positive(t, boxes.Scrollbar.Y, "overflow: scroll's horizontal scrollbar")
}

func TestAComputedColourIsItsValueInSRGB(t *testing.T) {
	cases := map[string]string{
		"hsl(120 30% 50%)":             "#59a659",
		"hsla(-300, 100%, 37.5%, 0.2)": "#bfbf0033",
		"hwb(120 20% 30%)":             "#33b333",
		"rgb(300 -10 128 / 50%)":       "#ff008080",
		"RED":                          "#ff0000",
		"transparent":                  "#00000000",
		"#336699":                      "#336699",
		"hsl(none none none)":          "hsl(none none none)",
		"rgb(from red r g b)":          "color(srgb 1 0 0)",
		"lab(50 20 30)":                "lab(50 20 30)",
	}
	for written, want := range cases {
		doc := usual.Document(embercss.CSS("#t { color: " + written + " }"))
		target := ui.Div(ui.ID("t"))
		doc.Body().Append(target)
		doc.Layout(geom.V2(320, 200))

		got, _ := embercss.ComputedValue(doc, target, "color")

		assert.Equal(t, want, got, written)
	}
}

func TestAComputedColourOfAnotherSpaceIsWrittenInIt(t *testing.T) {
	cases := map[string]string{
		"lab(20 0 10/50%)":                     "lab(20 0 10 / 0.5)",
		"lab(400 0 10 / 1)":                    "lab(100 0 10)",
		"LCH(10 20 1.28rad)":                   "lch(10 20 73.3386)",
		"lch(20 -20 -340deg / 110%)":           "lch(20 0 20)",
		"oklab(0.5 -0.1 0.1 / -10%)":           "oklab(0.5 -0.1 0.1 / 0)",
		"oklch(none 0.2 none / none)":          "oklch(none 0.2 none / none)",
		"color(srgb 10% .2 25%)":               "color(srgb 0.1 0.2 0.25)",
		"color(xyz 0.1 0.2 0.3 / 0.25)":        "color(xyz-d65 0.1 0.2 0.3 / 0.25)",
		"color(display-p3 1.5 0 none)":         "color(display-p3 1.5 0 none)",
		"color(display-p3-linear 0.3 0.5 0.7)": "color(display-p3-linear 0.3 0.5 0.7)",
		"color(srgb 400% 0 10 / 50%)":          "color(srgb 4 0 10 / 0.5)",
		"lab(from red l a b)":                  "lab(54.2905 80.8049 69.891)",
	}
	for written, want := range cases {
		doc := usual.Document(embercss.CSS("#t { color: " + written + " }"))
		target := ui.Div(ui.ID("t"))
		doc.Body().Append(target)
		doc.Layout(geom.V2(320, 200))

		got, _ := embercss.ComputedValue(doc, target, "color")

		assert.Equal(t, want, got, written)
	}
}

func TestAComputedCurrentColourIsTheElementsColour(t *testing.T) {
	cases := []struct{ declaration, property, want string }{
		{"border-top-color: currentcolor", "border-top-color", "#008000"},
		{"outline-color: currentColor", "outline-color", "#008000"},
		{"column-rule-color: currentcolor", "column-rule-color", "#008000"},
		{"caret-color: currentcolor", "caret-color", "#008000"},
		{"box-shadow: currentcolor 1px 1px", "box-shadow", "#008000 1px 1px 0px 0px"},
		{"border-left-style: solid", "border-left-color", "#008000"},
	}
	for _, c := range cases {
		doc := usual.Document(embercss.CSS("#t { color: green; " + c.declaration + " }"))
		target := ui.Div(ui.ID("t"))
		doc.Body().Append(target)
		doc.Layout(geom.V2(320, 200))

		got, _ := embercss.ComputedValue(doc, target, c.property)

		assert.Equal(t, c.want, got, c.declaration)
	}
}

func TestAComputedColourMixIsTheMixedColour(t *testing.T) {
	cases := []struct{ mix, want string }{
		{"color-mix(in srgb, red, blue)", "color(srgb 0.5 0 0.5)"},
		{"color-mix(in hsl, red, transparent)", "color(srgb 1 0 0 / 0.5)"},
		{"color-mix(in lab, lab(10 20 30), 25% lab(50 60 70))", "lab(20 30 40)"},
		{"color-mix(in lab, lab(10 20 30), lab(50 60 none))", "lab(30 40 30)"},
		{"color-mix(in oklch longer hue, oklch(1 0 20deg), oklch(1 0 320deg))", "oklch(1 0 170)"},
		{"color-mix(in srgb, red calc(60%), green, white, blue 50%)", "color(srgb 0.545455 0 0.454545)"},
		{"color-mix(in xyz, color(xyz 0.1 0.2 0.3), color(xyz 0.3 0.4 0.5))", "color(xyz-d65 0.2 0.3 0.4)"},
	}
	for _, c := range cases {
		doc := usual.Document(embercss.CSS("#t { color: " + c.mix + " }"))
		target := ui.Div(ui.ID("t"))
		doc.Body().Append(target)
		doc.Layout(geom.V2(320, 200))

		got, _ := embercss.ComputedValue(doc, target, "color")

		assert.Equal(t, c.want, got, c.mix)
	}
}

func TestAComputedRelativeColourIsTheColourItMakes(t *testing.T) {
	cases := []struct{ relative, want string }{
		{"rgb(from rebeccapurple r g b)", "color(srgb 0.4 0.2 0.6)"},
		{"rgb(from rgb(20%, 40%, 60%, 80%) r g b / alpha)", "color(srgb 0.2 0.4 0.6 / 0.8)"},
		{"rgb(from rebeccapurple 0 0 0)", "color(srgb 0 0 0)"},
		{"hsl(from hsl(0 50% 50%) h s l)", "color(srgb 0.75 0.25 0.25)"},
		{"hsl(from hsl(none 50% 50%) h s l)", "hsl(none 50% 50%)"},
		{"lab(from lab(10 20 30) l a b)", "lab(10 20 30)"},
		{"color(from color(srgb 0.1 0.2 0.3) srgb r g b)", "color(srgb 0.1 0.2 0.3)"},
		{"oklch(from oklch(0.5 0.1 30) l c calc(h + 10))", "oklch(0.5 0.1 40)"},
	}
	for _, c := range cases {
		doc := usual.Document(embercss.CSS("#t { color: " + c.relative + " }"))
		target := ui.Div(ui.ID("t"))
		doc.Body().Append(target)
		doc.Layout(geom.V2(320, 200))

		got, _ := embercss.ComputedValue(doc, target, "color")

		assert.Equal(t, c.want, got, c.relative)
	}
}

func TestAComputedAlphaFunctionIsItsColourWithThatAlpha(t *testing.T) {
	cases := []struct{ written, want string }{
		{"alpha(from red / 0.5)", "color(srgb 1 0 0 / 0.5)"},
		{"alpha(from rebeccapurple / 1)", "color(srgb 0.4 0.2 0.6)"},
		{"alpha(from red / 50%)", "color(srgb 1 0 0 / 0.5)"},
		{"alpha(from rgba(0, 0, 255, 0.5) / calc(alpha * 0.5))", "color(srgb 0 0 1 / 0.25)"},
		{"alpha(from color(display-p3 1 0 0) / 0.5)", "color(display-p3 1 0 0 / 0.5)"},
		{"alpha(from lab(50 20 30) / none)", "lab(50 20 30 / none)"},
	}
	for _, c := range cases {
		doc := usual.Document(embercss.CSS("#t { color: " + c.written + " }"))
		target := ui.Div(ui.ID("t"))
		doc.Body().Append(target)
		doc.Layout(geom.V2(320, 200))

		got, _ := embercss.ComputedValue(doc, target, "color")

		assert.Equal(t, c.want, got, c.written)
	}
}

func TestAComputedContrastColourIsBlackOrWhite(t *testing.T) {
	cases := []struct{ written, want string }{
		{"contrast-color(white)", "#000000"},
		{"contrast-color(black)", "#ffffff"},
		{"contrast-color(pink)", "#000000"},
		{"contrast-color(navy)", "#ffffff"},
		{"contrast-color(contrast-color(white))", "#ffffff"},
	}
	for _, c := range cases {
		doc := usual.Document(embercss.CSS("#t { background-color: " + c.written + " }"))
		target := ui.Div(ui.ID("t"))
		doc.Body().Append(target)
		doc.Layout(geom.V2(320, 200))

		got, _ := embercss.ComputedValue(doc, target, "background-color")

		assert.Equal(t, c.want, got, c.written)
	}
}
