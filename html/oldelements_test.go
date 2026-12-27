package html_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const narrow = `
.box {
  width: 60px;
  font-size: 10px;
  line-height: 10px;
}`

// heightOf is the height of a box 60px wide, on lines of 10px, that holds content.
func heightOf(content ...ui.Arg) float32 {
	box := html.Div(append(content, ui.Class("box"))...)
	d := usual.Document(css.CSS(narrow))
	d.Body().Append(box)
	d.Layout(geom.V2(400, 300))
	laid, _ := d.BoxOf(box)

	return laid.H
}

func TestANobrStaysOnOneLine(t *testing.T) {
	t.Parallel()

	const words = "several words on one line"

	assert.Greater(t, heightOf(ui.Text(words)), float32(10))
	assert.InDelta(t, 10, heightOf(ui.Element("nobr", ui.Text(words))), 0.01)
}

func TestALineBreaksAtAWbr(t *testing.T) {
	t.Parallel()

	const half = "breakable"

	whole := heightOf(ui.Text(half), ui.Text(half))
	split := heightOf(ui.Text(half), ui.Element("wbr"), ui.Text(half))

	assert.InDelta(t, 10, whole, 0.01)
	assert.InDelta(t, 20, split, 0.01)
}

func TestALineOfANobrBreaksAtItsWbr(t *testing.T) {
	t.Parallel()

	const half = "breakable"

	split := heightOf(ui.Element("nobr", ui.Text(half), ui.Element("wbr"), ui.Text(half)))

	assert.InDelta(t, 20, split, 0.01)
}

func TestAMarqueeIsABoxInItsLine(t *testing.T) {
	t.Parallel()

	marquee := ui.Element("marquee", ui.Class("wide"), ui.Text("news"))
	d := usual.Document(css.CSS(`.wide { width: 150px; }`))
	d.Body().Append(marquee)
	d.Layout(geom.V2(400, 300))
	laid, _ := d.BoxOf(marquee)

	assert.InDelta(t, 150, laid.W, 0.01)
}
