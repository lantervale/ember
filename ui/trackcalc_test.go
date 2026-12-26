package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestAGridLengthAndPercentageAreWrittenLengthFirst(t *testing.T) {
	sheet := "@keyframes move { from { grid-template-columns: 10px 20px; fit-tolerance: 10px } " +
		"to { grid-template-columns: 20% 40%; fit-tolerance: 20% } }\n" +
		"div { animation: move 100s linear -50s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	tracks, _ := css.ComputedValue(d, box, "grid-template-columns")
	tolerance, _ := css.ComputedValue(d, box, "fit-tolerance")

	assert.Equal(t, "calc(5px + 10%) calc(10px + 20%)", tracks)
	assert.Equal(t, "calc(5px + 10%)", tolerance)
}
