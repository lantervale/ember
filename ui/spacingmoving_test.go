package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestComputedSpacingsAreTheirValuesWhileTheyMove(t *testing.T) {
	sheet := "@keyframes spread { from { letter-spacing: 30px; word-spacing: 0px } " +
		"to { letter-spacing: 20px; word-spacing: 10% } }\n" +
		"div { animation: spread 100s linear -30s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	letters, _ := css.ComputedValue(d, box, "letter-spacing")
	words, _ := css.ComputedValue(d, box, "word-spacing")

	assert.Equal(t, "27px", letters, "30% of the way from 30px to 20px")
	assert.Equal(t, "3%", words, "30% of the way from 0px to 10%")
}

func TestAComputedLetterSpacingOfNoneIsNormalWhileItMoves(t *testing.T) {
	sheet := "@keyframes close { from { letter-spacing: -10px } to { letter-spacing: 10px } }\n" +
		"div { animation: close 100s linear -50s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	letters, _ := css.ComputedValue(d, box, "letter-spacing")

	assert.Equal(t, "normal", letters, "halfway from -10px to 10px")
}
