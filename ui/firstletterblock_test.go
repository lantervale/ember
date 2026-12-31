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

// A block has no first letter after a block in it that holds no text, as in Chrome, and has
// one after an empty inline element or a float.
func TestABlockWithoutTextEndsTheSearchForAFirstLetter(t *testing.T) {
	t.Parallel()

	plain := widthAfter(html.Br())
	for name, before := range map[string]*ui.Node{
		"an empty block":       html.Div(),
		"a block of a height":  html.Div(css.Style("height: 7px")),
		"a rule":               html.Hr(),
		"a block in contents":  html.Div(css.Style("display: contents"), html.Div()),
		"a block with a float": html.Div(html.Div(css.Style("float: right"), ui.Text("n"))),
	} {
		assert.InDelta(t, plain, widthAfter(before), 0.01, name)
	}

	for name, before := range map[string]*ui.Node{
		"an empty inline element": html.Span(),
		"an empty annotation":     html.Ruby(html.Rt()),
		"a float":                 html.Div(css.Style("float: right")),
	} {
		assert.Greater(t, widthAfter(before), plain+5, name)
	}
}

// widthAfter is how wide a text is after before, in a block whose first letter is large.
func widthAfter(before *ui.Node) float32 {
	doc := usual.Document(css.CSS(`
		section { font: 16px Go; }
		section::first-letter { font-size: 32px; }
	`))
	text := html.Span(ui.Text("Xe text"))
	doc.Body().Append(html.Section(before, text))
	doc.Layout(geom.V2(500, 400))

	return doc.BorderBox(text).W
}
