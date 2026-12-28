package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestASubgridOutsideAGridComputesToNone(t *testing.T) {
	alone := html.Div(css.Style("display: grid; grid-template-columns: subgrid [a]"))
	inside := html.Div(css.Style("display: grid; grid-column: span 2; grid-template-columns: subgrid [a]"))
	grid := html.Div(css.Style("display: grid; grid-template-columns: 10px 20px"))
	grid.Append(inside)
	d := usual.Document()
	d.Body().Append(alone, grid)
	d.Layout(geom.V2(800, 600))

	outside, _ := css.ComputedValue(d, alone, "grid-template-columns")
	within, _ := css.ComputedValue(d, inside, "grid-template-columns")

	assert.Equal(t, "none", outside)
	assert.Equal(t, "subgrid [a]", within)
}

func TestASubgridOfNoGridContainerKeepsItsValue(t *testing.T) {
	box := html.Div(css.Style("grid-template-columns: subgrid [a]"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "grid-template-columns")

	assert.Equal(t, "subgrid [a]", value)
}
