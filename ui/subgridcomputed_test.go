package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

func TestASubgridOutsideAGridComputesToNone(t *testing.T) {
	alone := ui.Div(ui.Style("display: grid; grid-template-columns: subgrid [a]"))
	inside := ui.Div(ui.Style("display: grid; grid-column: span 2; grid-template-columns: subgrid [a]"))
	grid := ui.Div(ui.Style("display: grid; grid-template-columns: 10px 20px"))
	grid.Append(inside)
	d := ui.NewDocument()
	d.Body().Append(alone, grid)
	d.Layout(geom.V2(800, 600))

	outside, _ := d.ComputedValue(alone, "grid-template-columns")
	within, _ := d.ComputedValue(inside, "grid-template-columns")

	assert.Equal(t, "none", outside)
	assert.Equal(t, "subgrid [a]", within)
}

func TestASubgridOfNoGridContainerKeepsItsValue(t *testing.T) {
	box := ui.Div(ui.Style("grid-template-columns: subgrid [a]"))
	d := ui.NewDocument()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := d.ComputedValue(box, "grid-template-columns")

	assert.Equal(t, "subgrid [a]", value)
}
