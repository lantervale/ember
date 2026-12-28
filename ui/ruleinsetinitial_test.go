package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestARuleInsetMovesFromItsInitialValue(t *testing.T) {
	sheet := "@keyframes move { from { column-rule-inset-cap-start: initial } " +
		"to { column-rule-inset-cap-start: 10px } }\n" +
		"div { animation: move 100s linear -50s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "column-rule-inset-cap-start")

	assert.Equal(t, "5px", value, "halfway from 0px to 10px")
}
