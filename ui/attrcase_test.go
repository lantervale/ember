package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	emberhtml "github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// An attr() names an HTML element's attribute whatever its case, as the
// tree holds the names lowercased (WPT content-attr-case-001), and an SVG
// element's by its case, viewBox.
func TestAnAttrNamesAnAttributeWhateverItsCase(t *testing.T) {
	t.Parallel()
	doc := usual.Document(css.CSS(`div::before { content: attr(Title) }
span::before { content: attr(DATA-X, "none") }
p { width: attr(Data-W px) }
svg { content: attr(viewBox) }`))
	div := emberhtml.Div(ui.Attr("title", "PASS"))
	span := emberhtml.Span(ui.Attr("data-x", "x"))
	par := emberhtml.P(ui.Attr("data-w", "30"))
	drawing := emberhtml.Svg(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`, ui.Attr("viewBox", "0 0 10 10"))
	doc.Body().Append(div, span, par, drawing)

	doc.Layout(geom.V2(400, 300))

	content, _ := css.ComputedPseudoValue(doc, div, "before", "content")
	assert.Equal(t, `"PASS"`, content)
	content, _ = css.ComputedPseudoValue(doc, span, "before", "content")
	assert.Equal(t, `"x"`, content)
	width, _ := css.ComputedValue(doc, par, "width")
	assert.Equal(t, "30px", width)
	viewBox, _ := css.ComputedValue(doc, drawing, "content")
	assert.Equal(t, `"0 0 10 10"`, viewBox, "an SVG attribute keeps its case: as written first")
}

// On an HTML element attr() looks for the lowercase name and nothing else
// (WPT attr-case-sensitivity-002); on one of MathML for the name as written.
func TestAnAttrOnAnHTMLElementLooksForTheLowercaseNameOnly(t *testing.T) {
	t.Parallel()
	doc := usual.Document(css.CSS(asksResult))
	html := emberhtml.Div(ui.Attr("RESULT", "FAIL"))
	math := dom.NewElementNS("http://www.w3.org/1998/Math/MathML", "mi")
	math.AddClass("asks")
	math.SetAttr("RESULT", "PASS")
	doc.Body().Append(html, math)

	doc.Layout(geom.V2(400, 300))

	assert.Equal(t, `"none"`, resultOf(doc, html), "the capitals are not result")
	assert.Equal(t, `"PASS"`, resultOf(doc, math))
}

// TestTheCaseOfNamesIsThePages moves one element between the page of an XML document and one of
// HTML: which name attr() looks for is the page's to say.
func TestTheCaseOfNamesIsThePages(t *testing.T) {
	t.Parallel()
	xml := usual.Document(css.CSS(asksResult), ui.ExactNames())
	html := usual.Document(css.CSS(asksResult))
	moved := emberhtml.Div(ui.Attr("RESULT", "exact"), ui.Attr("result", "lower"))

	for _, at := range []struct {
		page *ui.Document
		want string
	}{
		{xml, `"exact"`},
		{html, `"lower"`},
		{xml, `"exact"`},
	} {
		at.page.Body().Append(moved)
		at.page.Layout(geom.V2(400, 300))

		assert.Equal(t, at.want, resultOf(at.page, moved))
	}
}

const asksResult = `div::before, .asks::before { content: attr(RESULT, "none") }`

func resultOf(d *ui.Document, n *ui.Node) string {
	content, _ := css.ComputedPseudoValue(d, n, "before", "content")

	return content
}
