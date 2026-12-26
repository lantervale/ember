package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestColumnsComputeWithTheirHeight(t *testing.T) {
	box := html.Div(css.Style("font-size: 40px; columns: 2 0.25em / 2.5em"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	columns, _ := css.ComputedValue(d, box, "columns")
	height, _ := css.ComputedValue(d, box, "column-height")
	wrap, _ := css.ComputedValue(d, box, "column-wrap")

	assert.Equal(t, "10px 2 / 100px", columns)
	assert.Equal(t, "100px", height)
	assert.Equal(t, "auto", wrap)
}

func TestAColumnHeightMovesAsALength(t *testing.T) {
	sheet := "@keyframes taller { from { column-height: 100px } to { column-height: 200px } }\n" +
		"div { animation: taller 100s linear -50s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	height, _ := css.ComputedValue(d, box, "column-height")

	assert.Equal(t, "150px", height)
}
