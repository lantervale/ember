package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// A flex column that wraps is as wide as the lines its height breaks it into, and at its
// narrowest as its widest item.
func TestWidthOfAWrappingColumn(t *testing.T) {
	t.Parallel()

	for style, width := range map[string]float32{
		"height: auto":                         40,
		"height: 50px":                         70,
		"max-height: 50px":                     70,
		"max-height: 50%":                      70,
		"height: 50px; width: min-content":     40,
		"max-height: 50px; width: min-content": 40,
	} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			section { float: left; height: 100px; }
			div { display: flex; flex-flow: column wrap; align-content: start; }
			b { width: 40px; height: 30px; }
			i { width: 30px; height: 30px; }
		`))
		column := html.Div(css.Style(style), html.B(), html.I())
		doc.Body().Append(html.Section(column))
		doc.Layout(geom.V2(600, 400))

		assert.InDelta(t, width, doc.BorderBox(column).W, 0.01, style)
	}
}
