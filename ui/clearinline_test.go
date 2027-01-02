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

// A float among the words of a line that clears another beside that line goes under the line,
// not only under the other float; one that clears nothing there stays in the line.
func TestAFloatThatClearsAmongWordsGoesUnderItsLine(t *testing.T) {
	t.Parallel()

	for clearing, top := range map[string]float32{"left": 20, "both": 20, "right": 0, "none": 0} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			p { margin: 0; width: 300px; font: 16px/20px Go; }
			i { float: left; width: 40px; height: 12px; }
			b { float: right; width: 25px; height: 12px; clear: ` + clearing + `; }
		`))
		float := html.B()
		doc.Body().Append(html.P(html.I(), ui.Text("ab "), float, ui.Text("ab")))
		doc.Layout(geom.V2(400, 400))

		assert.InDelta(t, top, doc.BorderBox(float).Y, 0.01, clearing)
	}
}

// A float with no word before it on its line starts below the float it clears, not below the
// whole line: the words after it stand beside it.
func TestAFloatThatClearsBeforeTheWordsOfItsLineStaysOverThem(t *testing.T) {
	t.Parallel()

	doc := usual.Document(css.CSS(`
		body { margin: 0; }
		p { margin: 0; width: 300px; font: 16px/20px Go; }
		i { float: left; width: 40px; height: 12px; }
		b { float: right; width: 25px; height: 12px; clear: left; }
	`))
	float := html.B()
	doc.Body().Append(html.P(ui.Text("ab"), html.Br(), html.I(), float, ui.Text("ab")))
	doc.Layout(geom.V2(400, 400))

	assert.InDelta(t, 32, doc.BorderBox(float).Y, 0.01)
}
