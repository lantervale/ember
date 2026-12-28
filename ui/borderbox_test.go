package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestADocumentSaysWhereItsNodesAre(t *testing.T) {
	card := html.Div(css.Style("margin: 10px; padding: 5px; border: 1px solid; width: 100px; height: 20px"))
	hidden := html.Div(css.Style("display: none; width: 9px"))
	page, other := usual.Document(css.CSS("body { margin: 0 }")), usual.Document()
	page.Body().Append(card, hidden)

	before := page.BorderBox(card)
	page.Layout(geom.V2(400, 300))
	other.Layout(geom.V2(400, 300))

	assert.Zero(t, before, "it is not laid out")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 100, H: 20}, page.BorderBox(card), "its padding and border too")
	assert.Zero(t, page.BorderBox(hidden), "it is not shown")
	assert.Zero(t, other.BorderBox(card), "it is another page's")
	assert.Zero(t, page.BorderBox(nil))
	assert.Zero(t, page.BorderBox(html.Div()), "it is in no page")

	card.Remove()

	assert.Zero(t, page.BorderBox(card), "it was taken out")
}
