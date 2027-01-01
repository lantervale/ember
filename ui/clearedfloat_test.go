package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// What clears a float stands right below it, beside one of the other side that reaches lower;
// where it has no room there it goes below that one too, a float of no height as any other.
func TestWhatClearsAFloatStandsBesideAnother(t *testing.T) {
	t.Parallel()

	for style, top := range map[string]float32{
		"float: left; width: 5px; height: 30px":         21,
		"float: left; width: 60px; height: 30px":        36,
		"float: left; width: 60px; height: 0":           36,
		"display: flow-root; width: 5px; height: 30px":  21,
		"display: flow-root; width: 60px; height: 30px": 36,
	} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			section { display: flow-root; width: 90px; }
			b { float: right; width: 36px; height: 36px; }
			i { float: left; width: 31px; height: 21px; }
			div { clear: left; }
		`))
		clearing := html.Div(css.Style(style))
		doc.Body().Append(html.Section(html.B(), html.I(), clearing))
		doc.Layout(geom.V2(400, 400))

		assert.InDelta(t, top, doc.BorderBox(clearing).Y, 0.01, style)
	}
}
