package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// drawnRange is an element of no known tag given range, its look the engine's, in a line
// as a range input is.
func drawnRange(args ...ui.Arg) *ui.Node {
	look := ui.Styled(
		style.Appearance(style.AppearanceAuto),
		style.Display(style.DisplayInlineBlock),
	)

	return ui.Element("x-range", append([]ui.Arg{ui.Range(), look}, args...)...)
}

func TestAnElementDrawnAsARangeIsLaidOutAsARangeInput(t *testing.T) {
	bare := css.CSS(`input { margin: 0; } .percent { width: 50%; }`)
	places := map[string]string{
		"in a line":            "",
		"in a grid":            "display: grid",
		"in a row":             "display: flex",
		"in a narrow row":      "display: flex; width: 40px",
		"down a vertical line": "writing-mode: vertical-lr",
	}
	for name, place := range places {
		t.Run(name, func(t *testing.T) {
			input := html.Input(ui.Type("range"))
			drawn := drawnRange()
			l := liveDocWith(t, []ui.DocumentOption{bare},
				html.Div(css.Style(place), input),
				html.Div(css.Style(place), drawn),
			)
			l.frames(1)

			assert.Positive(t, l.doc.BorderBox(input).W)
			assert.Equal(t, l.doc.BorderBox(input).W, l.doc.BorderBox(drawn).W)
			assert.Equal(t, l.doc.BorderBox(input).H, l.doc.BorderBox(drawn).H)
		})
	}
}

func TestAPercentageOfARowCountsForNothingInAnElementDrawnAsARange(t *testing.T) {
	inRow := func(n *ui.Node) *ui.Node {
		row := html.Div(css.Style("display: inline-flex"), n)

		return html.Div(css.Style("display: flex; width: 20px"), row)
	}
	input := html.Input(ui.Type("range"), css.Style("margin: 0; width: 50%"))
	drawn := drawnRange(css.Style("width: 50%"))
	l := liveDoc(t, inRow(input), inRow(drawn))
	l.frames(1)

	assert.Equal(t, l.doc.BorderBox(input).W, l.doc.BorderBox(drawn).W)
}

func TestARangeTakesItsSizeWithItsLook(t *testing.T) {
	const drawn = "drawn"
	look := ui.Styles(style.Sheet("mine",
		style.Rule(selector.Tag("x-range"),
			style.Display(style.DisplayInlineBlock),
		),
		style.Rule(selector.Class(drawn),
			style.Appearance(style.AppearanceAuto),
		),
	))
	n := ui.Element("x-range", ui.Range())
	l := liveDocWith(t, []ui.DocumentOption{look}, n)
	l.frames(1)
	assert.Zero(t, l.doc.BorderBox(n).W, "nothing of its own")

	n.AddClass(drawn)
	l.frames(1)
	assert.Equal(t, geom.V2(129, 16), geom.V2(l.doc.BorderBox(n).W, l.doc.BorderBox(n).H), "drawn: a range input's size")

	n.RemoveClass(drawn)
	l.frames(1)
	assert.Zero(t, l.doc.BorderBox(n).W, "and left to its rules again")
}

func TestARangeInputTakesItsSizeWithItsLook(t *testing.T) {
	const bare = "bare"
	sheet := css.CSS(`input { margin: 0; } .bare { appearance: none; } .bare::-webkit-slider-thumb { appearance: none; }`)
	n := html.Input(ui.Type("range"), ui.Class(bare))
	l := liveDocWith(t, []ui.DocumentOption{sheet}, n)
	l.frames(1)
	thin := l.doc.BorderBox(n).H

	n.RemoveClass(bare)
	l.frames(1)
	assert.Equal(t, float32(16), l.doc.BorderBox(n).H)

	n.AddClass(bare)
	l.frames(1)
	assert.Equal(t, thin, l.doc.BorderBox(n).H)
}
