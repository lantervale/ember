package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// An inline element lies on its lines, and a transform turns no such
// box, as CSS Transforms says of what is not a transformable element:
// it is drawn and hit where its line holds it. An inline-block moves.
// From WPT's css-transforms-3d-on-anonymous-block-001.
func TestATransformMovesNoInlineElement(t *testing.T) {
	sheet := `body {
	margin: 0;
	font-size: 20px;
}

.moved {
	transform: translateX(200px);
}

.block {
	display: inline-block;
}`
	doc := usual.Document(css.CSS(sheet))
	inline := html.Span(ui.Class("moved"), ui.Text("Test"))
	block := html.Span(ui.Class("moved", "block"), ui.Text("Test"))
	doc.Body().Append(html.P(inline), html.P(block))

	doc.Layout(geom.V2(800, 600))

	laid, _ := doc.BoxOf(inline)
	shown, _ := ui.TransformedBox(doc, inline)
	assert.Equal(t, laid, shown, "the inline element is shown where it is laid out")
	centre := geom.V2(laid.X+laid.W/2, laid.Y+laid.H/2)
	assert.Same(t, inline, doc.ElementAt(centre), "and hit there")

	laid, _ = doc.BoxOf(block)
	shown, _ = ui.TransformedBox(doc, block)
	assert.InDelta(t, laid.X+200, shown.X, 0.01, "the inline-block is moved")
}
