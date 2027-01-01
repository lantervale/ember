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

// A line of nothing but a br stays beside a float wider than the block, which leaves it no
// room but takes none it needs; an indent is room it needs.
func TestALineOfABrStaysBesideAFloatWiderThanItsBlock(t *testing.T) {
	t.Parallel()

	for indent, height := range map[string]float32{"0": 40, "10px": 52} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			p { margin: 0; width: 100px; font: 16px/20px Go; text-indent: ` + indent + `; }
			b { float: left; width: 120px; height: 12px; }
		`))
		text := html.P(html.B(), html.Br(), ui.Text("go on"))
		doc.Body().Append(text)
		doc.Layout(geom.V2(400, 400))

		assert.InDelta(t, height, doc.BorderBox(text).H, 0.01, indent)
	}
}

// Where a float of the other side stands under the wide one, the line goes under the wide one
// too. Where that float is on the same side, the line stays beside the wide one, and only the
// words after it go under.
func TestALineOfABrGoesUnderAWideFloatWithAnotherBelowIt(t *testing.T) {
	t.Parallel()

	for side, height := range map[string]float32{"right": 70, "left": 50} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			p { margin: 0; width: 100px; font: 16px/20px Go; }
			b { float: left; width: 120px; height: 30px; }
			i { float: ` + side + `; width: 20px; height: 12px; }
		`))
		text := html.P(html.B(), html.I(), html.Br(), ui.Text("go on"))
		doc.Body().Append(text)
		doc.Layout(geom.V2(400, 400))

		assert.InDelta(t, height, doc.BorderBox(text).H, 0.01, side)
	}
}

// A line of words from right to left that does not wrap starts from the end of its room,
// before the block where a float takes more than all of it.
func TestALineFromRightToLeftStartsAtTheEndOfItsRoom(t *testing.T) {
	t.Parallel()

	doc := usual.Document(css.CSS(`
		body { margin: 0; }
		p { margin: 0 200px; width: 100px; font: 16px/20px Go; direction: rtl; white-space: nowrap; }
		b { float: right; width: 150px; height: 30px; }
	`))
	words := html.Span(ui.Text("go on"))
	doc.Body().Append(html.P(html.B(), words))
	doc.Layout(geom.V2(600, 400))

	box := doc.BorderBox(words)

	assert.InDelta(t, 150, box.X+box.W, 0.01)
}
