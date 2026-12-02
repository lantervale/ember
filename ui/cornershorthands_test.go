package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

func TestACornerShorthandComputes(t *testing.T) {
	box := ui.Div(ui.Style("font-size: 16px; corner: 3% 5rem superellipse(0.4)"))
	d := ui.NewDocument()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	corner, _ := d.ComputedValue(box, "corner")

	assert.Equal(t, "superellipse(0.4) 3% 80px", corner)
}

func TestACornerShorthandsRadiiComputeAsFewAsSayThem(t *testing.T) {
	box := ui.Div(ui.Style("corner-top-left: 2% notch; corner-bottom-right: 0 bevel"))
	d := ui.NewDocument()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	topLeft, _ := d.ComputedValue(box, "corner-top-left")
	bottomRight, _ := d.ComputedValue(box, "corner-bottom-right")

	assert.Equal(t, "superellipse(-infinity) 2%", topLeft)
	assert.Equal(t, "superellipse(0)", bottomRight)
}
