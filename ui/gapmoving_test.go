package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestANormalGapReadsNormalWhileItFlips(t *testing.T) {
	sheet := "@keyframes widen { from { row-gap: normal } to { row-gap: 20px } }\n" +
		"div { animation: widen 100s linear -40s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	gap, _ := css.ComputedValue(d, box, "row-gap")

	assert.Equal(t, "normal", gap, "normal and a length flip halfway")
}
