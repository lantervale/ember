package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const (
	inHTML = "http://www.w3.org/1999/xhtml"
	inSVG  = "http://www.w3.org/2000/svg"
	inXML  = "urn:other"
)

// pageOf is a page whose body holds nodes, and its Document under sheet.
func pageOf(sheet string, nodes ...*ui.Node) *ui.Document {
	page := dom.NewOfKind(dom.KindDocument, "", "")
	top, body := dom.NewElementNS(inHTML, "html"), dom.NewElementNS(inHTML, "body")
	page.Append(top)
	top.Append(body)
	body.Append(nodes...)

	d := usual.Document(ui.Page(page), ui.BrowserSheets(), ui.ScrollingViewport(), css.CSS(sheet))
	d.Layout(geom.V2(300, 200))

	return d
}

// TestASheetNamesTheElementsOfEveryNamespace has names HTML has, on elements that are none of
// HTML's: a type selector of a sheet asks for them all, in any case, and the look HTML gives
// its own does not. The answers are Chrome 158's.
func TestASheetNamesTheElementsOfEveryNamespace(t *testing.T) {
	const sheet = `
		a { font-weight: 900; }
		A { font-style: oblique; }
		q { font-weight: 700; }
		linearGradient { font-weight: 800; }
		LINEARGRADIENT { font-style: italic; }
		lineargradient stop { font-size: 33px; }
		g:has(a) { font-size: 34px; }
		g a tspan { font-size: 32px; }
		:is(title) { font-size: 35px; }
	`
	group := dom.NewElementNS(inSVG, "g")
	link, words := dom.NewElementNS(inSVG, "a"), dom.NewElementNS(inSVG, "tspan")
	gradient, stop := dom.NewElementNS(inSVG, "linearGradient"), dom.NewElementNS(inSVG, "stop")
	title, quote := dom.NewElementNS(inSVG, "title"), dom.NewElementNS(inXML, "q")
	group.Append(link)
	link.Append(words)
	gradient.Append(stop)
	d := pageOf(sheet, group, gradient, title, quote)

	for _, c := range []struct {
		name           string
		of             *ui.Node
		property, want string
	}{
		{"an a of SVG", link, "font-weight", "900"},
		{"an a of SVG, asked for in capitals", link, "font-style", "oblique"},
		{"an a of SVG looks like no link of HTML", link, "text-decoration-line", "none"},
		{"what holds an a of SVG", group, "font-size", "34px"},
		{"what is in an a of SVG", words, "font-size", "32px"},
		{"a name with a capital", gradient, "font-weight", "800"},
		{"a name with a capital, in capitals", gradient, "font-style", "italic"},
		{"what is in one with a capital", stop, "font-size", "33px"},
		{"a title of SVG, among alternatives", title, "font-size", "35px"},
		{"a q of another namespace", quote, "font-weight", "700"},
	} {
		got, _ := css.ComputedValue(d, c.of, c.property)
		assert.Equal(t, c.want, got, c.name)
	}
}

// TestASheetThatComesNamesTheElementsOfEveryNamespace adds a sheet to a page that is styled.
func TestASheetThatComesNamesTheElementsOfEveryNamespace(t *testing.T) {
	link := dom.NewElementNS(inSVG, "a")
	d := pageOf("", link)

	css.AddSheet(d, "a { font-weight: 900; }")
	d.Layout(geom.V2(300, 200))

	got, _ := css.ComputedValue(d, link, "font-weight")
	assert.Equal(t, "900", got)
}

// TestAValuesCaseIsLeftAsideOnHTMLAlone asks for a type in small letters. The answers are WPT's
// selectors/attribute-selectors/attribute-case/value-case-sensitivity-svg.
func TestAValuesCaseIsLeftAsideOnHTMLAlone(t *testing.T) {
	ofHTML, ofSVG, ofNone := dom.NewElementNS(inHTML, "b"), dom.NewElementNS(inSVG, "a"), dom.NewElementNS("", "x")
	for _, n := range []*ui.Node{ofHTML, ofSVG, ofNone} {
		n.SetAttr("type", "FOO")
	}
	d := pageOf(`[type="foo"] { font-size: 30px; }`, ofHTML, ofSVG, ofNone)

	for n, want := range map[*ui.Node]string{ofHTML: "30px", ofSVG: "16px", ofNone: "16px"} {
		got, _ := css.ComputedValue(d, n, "font-size")
		assert.Equal(t, want, got, dom.NamespaceOf(n))
	}
}

// TestAnAttributeIsAskedForInAnyNamespace gives, changes and takes away an attribute that
// [*|kind] asks for and [kind] does not.
func TestAnAttributeIsAskedForInAnyNamespace(t *testing.T) {
	n, below := dom.NewElementNS(inHTML, "div"), dom.NewElementNS(inHTML, "p")
	n.Append(below)
	d := pageOf(`
		[*|kind] { font-size: 31px; }
		[*|kind="b"] p { font-weight: 800; }
		[kind] { font-style: italic; }
	`, n)
	said := func() [3]string {
		d.Layout(geom.V2(300, 200))
		size, _ := css.ComputedValue(d, n, "font-size")
		style, _ := css.ComputedValue(d, n, "font-style")
		weight, _ := css.ComputedValue(d, below, "font-weight")

		return [3]string{size, style, weight}
	}
	assert.Equal(t, [3]string{"16px", "normal", "400"}, said())

	dom.SetAttrNS(n, inXML, "o:kind", "a")
	assert.Equal(t, [3]string{"31px", "normal", "400"}, said())

	dom.SetAttrNS(n, inXML, "o:kind", "b")
	assert.Equal(t, [3]string{"31px", "normal", "800"}, said())

	dom.RemoveAttrNS(n, inXML, "kind")
	assert.Equal(t, [3]string{"16px", "normal", "400"}, said())

	n.SetAttr("kind", "a")
	assert.Equal(t, [3]string{"31px", "italic", "400"}, said())
}

// TestTheCaseOfAnAttributesNameCountsOnHTMLAlone asks for a viewBox in small letters and with its
// capital: the name of an attribute has any case but on an element of HTML, as in Chrome 158.
func TestTheCaseOfAnAttributesNameCountsOnHTMLAlone(t *testing.T) {
	boxed, bare := dom.NewElementNS(inSVG, "svg"), dom.NewElementNS(inSVG, "svg")
	written := dom.NewElementNS(inHTML, "b")
	dom.SetAttrNS(boxed, "", "viewBox", "0 0 1 1")
	dom.SetAttrNS(written, "", "viewBox", "0 0 1 1")
	d := pageOf(`
		[viewBox] { font-weight: 800; }
		[viewbox] { font-style: italic; }
		svg:not([viewBox]) { font-size: 30px; }
	`, boxed, bare, written)

	for _, c := range []struct {
		name string
		of   *ui.Node
		want [3]string
	}{
		{"an svg with one", boxed, [3]string{"800", "italic", "16px"}},
		{"an svg without", bare, [3]string{"400", "normal", "30px"}},
		{"an element of HTML", written, [3]string{"700", "normal", "16px"}},
	} {
		weight, _ := css.ComputedValue(d, c.of, "font-weight")
		style, _ := css.ComputedValue(d, c.of, "font-style")
		size, _ := css.ComputedValue(d, c.of, "font-size")
		assert.Equal(t, c.want, [3]string{weight, style, size}, c.name)
	}
}
