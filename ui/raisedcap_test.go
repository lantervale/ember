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

// A raised drop cap and its first line go round a float that ends above that line, as the cap
// stands beside it from the paragraph's top.
func TestARaisedDropCapStandsBesideAFloatOverItsFirstLine(t *testing.T) {
	t.Parallel()

	alone := lineBesideCap("3 1", "display: none", "Xe")
	after := lineBesideCap("3 1", "width: 22px; height: 30px", "Xe")

	assert.InDelta(t, 40, alone.Y, 0.01)
	assert.InDelta(t, 40, after.Y, 0.01)
	assert.InDelta(t, alone.X+22, after.X, 0.01)
}

// Where the cap finds no room beside a float and goes under it, its first line goes with it.
func TestTheFirstLineGoesDownWithItsDropCap(t *testing.T) {
	t.Parallel()

	for letter, raise := range map[string]float32{"3": 0, "3 2": 20, "3 1": 40} {
		line := lineBesideCap(letter, "width: 160px; height: 12px", "Xe")
		assert.InDelta(t, 12+raise, line.Y, 0.01, letter)
	}
}

// A first word with no room beside a cap that stands on its line goes under that whole line,
// not under the cap's baseline.
func TestALongFirstWordGoesUnderTheLineOfItsDropCap(t *testing.T) {
	t.Parallel()

	for letter, under := range map[string]float32{"1": 20, "3 1": 60} {
		line := lineBesideCap(letter, "display: none", "Xetraordinarilyfarandlong")
		assert.InDelta(t, under, line.Y, 0.01, letter)
		assert.InDelta(t, 0, line.X, 0.01, letter)
	}
}

// lineBesideCap is where the letter after a drop cap of initial-letter letter stands in a
// paragraph 180px wide that starts with the word first and follows a float of style float.
func lineBesideCap(letter, float, first string) geom.Rect {
	doc := usual.Document(css.CSS(`
		body { margin: 0; }
		p { margin: 0; width: 180px; font: 16px/20px Go; }
		p::first-letter { initial-letter: ` + letter + `; }
		i { float: left; }
	`))
	text := html.P(ui.Text(first + " ab ab ab ab ab ab ab ab"))
	doc.Body().Append(html.I(css.Style(float)), text)
	doc.Layout(geom.V2(400, 400))

	return doc.TextRects(text.Children()[0], 1, 2)[0]
}
