package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

// An attr() names an HTML element's attribute whatever its case, as the
// tree holds the names lowercased (WPT content-attr-case-001), and an SVG
// element's by its case, viewBox.
func TestAnAttrNamesAnAttributeWhateverItsCase(t *testing.T) {
	t.Parallel()
	doc := ui.NewDocument(css.CSS(`div::before { content: attr(Title) }
span::before { content: attr(DATA-X, "none") }
p { width: attr(Data-W px) }
svg { content: attr(viewBox) }`))
	div := ui.Div(ui.Attr("title", "PASS"))
	span := ui.Span(ui.Attr("data-x", "x"))
	par := ui.P(ui.Attr("data-w", "30"))
	drawing := ui.Svg(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`, ui.Attr("viewBox", "0 0 10 10"))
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
