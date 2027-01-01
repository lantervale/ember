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

// A float in the middle of a word leaves the word on its line, past the line's end where
// there is no room for both; where the word goes to the next line, the float goes with it;
// and the space before a float takes no room from it.
func TestAFloatInAWordStaysWithIt(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		before, after string
		width         string
		word, float   float32
	}{
		"no room for both":       {before: "ab", after: "ab", width: "40px", word: 0, float: 0},
		"the word wraps":         {before: "xx ab", after: "ab", width: "60px", word: 20, float: 20},
		"a space before a float": {before: "ab ", after: "ab", width: "30px", word: 20, float: 0},
	} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			p { margin: 0; font: 16px/20px Go; }
			b { float: left; width: 10px; height: 12px; }
		`))
		float := html.B()
		after := html.Span(ui.Text(c.after))
		text := html.P(css.Style("width: "+c.width), html.Span(ui.Text(c.before)), float, after)
		end := html.P(ui.Text("end"))
		doc.Body().Append(text, end)
		doc.Layout(geom.V2(400, 400))

		assert.InDelta(t, c.float, doc.BorderBox(float).Y, 0.01, name)
		assert.InDelta(t, c.word+20, doc.BorderBox(end).Y, 0.01, name)
	}
}
