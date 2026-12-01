package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

func TestCornerShapesComputeToSuperellipses(t *testing.T) {
	box := ui.Div(ui.Style("corner-shape: bevel superellipse(0.1) round square"))
	d := ui.NewDocument()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	shape, _ := d.ComputedValue(box, "corner-shape")
	topLeft, _ := d.ComputedValue(box, "corner-top-left-shape")

	assert.Equal(t, "superellipse(0) superellipse(0.1) superellipse(1) superellipse(infinity)", shape)
	assert.Equal(t, "superellipse(0)", topLeft)
}
