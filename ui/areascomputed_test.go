package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

func TestGridTemplateAreasComputeOneSpaceApart(t *testing.T) {
	box := ui.Div(ui.Style(`display: grid; grid-template-areas: "a   b" ".. c"`))
	d := ui.NewDocument()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	areas, _ := d.ComputedValue(box, "grid-template-areas")

	assert.Equal(t, `"a b" ". c"`, areas)
}
