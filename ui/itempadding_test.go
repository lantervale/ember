package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// An item of a row is as wide as its content and its padding, one in percent being a share of
// the row: it does not take its content's room.
func TestAnItemKeepsItsContentBesideAPaddingInPercent(t *testing.T) {
	t.Parallel()

	for padding, width := range map[string]float32{
		"0":                  60,
		"0 10%":              140,
		"0 calc(10% + 5px)":  150,
		"0 calc(10% - 60px)": 60,
	} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			section { display: flex; width: 400px; }
			b { width: 60px; height: 20px; }
			div { display: flex; }
		`))
		item := html.Div(css.Style("padding: "+padding), html.B())
		doc.Body().Append(html.Section(item))
		doc.Layout(geom.V2(600, 400))

		assert.InDelta(t, width, doc.BorderBox(item).W, 0.01, padding)
	}
}

// A table that is an item of a row shrinks with the others, whatever width it asks for.
func TestATableShrinksInARow(t *testing.T) {
	t.Parallel()

	for _, width := range []string{"100%", "50%", "120px"} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			section { display: flex; width: 90px; }
			div { display: table; width: ` + width + `; }
			b { display: block; width: 10px; height: 20px; }
		`))
		first := html.Div(html.B())
		doc.Body().Append(html.Section(first, html.Div(html.B()), html.Div(html.B())))
		doc.Layout(geom.V2(600, 400))

		assert.InDelta(t, 30, doc.BorderBox(first).W, 0.01, width)
	}
}
