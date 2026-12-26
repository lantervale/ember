package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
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
// (WPT attr-case-sensitivity-002); where the element says the case of its
// names counts (MathML, an XML document), for the name as written.
func TestAnAttrOnAnHTMLElementLooksForTheLowercaseNameOnly(t *testing.T) {
	t.Parallel()
	doc := usual.Document(css.CSS(`div::before { content: attr(RESULT, "none") }`))
	html := emberhtml.Div(ui.Attr("RESULT", "FAIL"))
	exact := emberhtml.Div(ui.Attr("RESULT", "PASS"), ui.ExactNames())
	doc.Body().Append(html, exact)

	doc.Layout(geom.V2(400, 300))

	content, _ := css.ComputedPseudoValue(doc, html, "before", "content")
	assert.Equal(t, `"none"`, content, "the capitals are not result")
	content, _ = css.ComputedPseudoValue(doc, exact, "before", "content")
	assert.Equal(t, `"PASS"`, content)
	assert.True(t, exact.ExactNames())
	assert.False(t, html.ExactNames())
}

func TestSayingTheCaseCountsRestylesTheElement(t *testing.T) {
	t.Parallel()
	doc := usual.Document(css.CSS(`div::before { content: attr(RESULT, "none") }`))
	div := emberhtml.Div(ui.Attr("RESULT", "PASS"))
	doc.Body().Append(div)
	doc.Layout(geom.V2(400, 300))

	div.SetExactNames(true)
	doc.Layout(geom.V2(400, 300))

	content, _ := css.ComputedPseudoValue(doc, div, "before", "content")
	assert.Equal(t, `"PASS"`, content)
}
