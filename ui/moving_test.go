package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

func TestAComputedValueIsTheTransitionsValueWhileItRuns(t *testing.T) {
	box := ui.Div(ui.Style("width: 100px"))
	d := ui.NewDocument()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	box.SetStyle("width: 200px; transition: width 100s linear -50s")
	value, _ := d.ComputedValue(box, "width")

	assert.Equal(t, "150px", value, "halfway from 100px to 200px")
}

func TestAComputedValueIsTheAnimationsValueWhileItRuns(t *testing.T) {
	sheet := "@keyframes grow { from { margin-left: 10px } to { margin-left: 30% } }\n" +
		"div { animation: grow 100s linear -25s }"
	box := ui.Div()
	d := ui.NewDocument(ui.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := d.ComputedValue(box, "margin-left")

	assert.Equal(t, "calc(7.5% + 7.5px)", value, "a quarter of the way from 10px to 30%")
}

func TestAComputedValueIsTheDeclaredOneOnceNothingMovesIt(t *testing.T) {
	box := ui.Div(ui.Style("width: 10em; font-size: 10px"))
	d := ui.NewDocument()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := d.ComputedValue(box, "width")

	assert.Equal(t, "100px", value)
}
