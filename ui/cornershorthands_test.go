package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestACornerShorthandComputes(t *testing.T) {
	box := html.Div(css.Style("font-size: 16px; corner: 3% 5rem superellipse(0.4)"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	corner, _ := css.ComputedValue(d, box, "corner")

	assert.Equal(t, "superellipse(0.4) 3% 80px", corner)
}

func TestACornerShorthandsRadiiComputeAsFewAsSayThem(t *testing.T) {
	box := html.Div(css.Style("corner-top-left: 2% notch; corner-bottom-right: 0 bevel"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	topLeft, _ := css.ComputedValue(d, box, "corner-top-left")
	bottomRight, _ := css.ComputedValue(d, box, "corner-bottom-right")

	assert.Equal(t, "superellipse(-infinity) 2%", topLeft)
	assert.Equal(t, "superellipse(0)", bottomRight)
}
