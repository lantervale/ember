package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestGridTemplateAreasComputeOneSpaceApart(t *testing.T) {
	box := html.Div(css.Style(`display: grid; grid-template-areas: "a   b" ".. c"`))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	areas, _ := css.ComputedValue(d, box, "grid-template-areas")

	assert.Equal(t, `"a b" ". c"`, areas)
}
