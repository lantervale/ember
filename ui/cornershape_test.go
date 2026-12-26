package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestCornerShapesComputeToSuperellipses(t *testing.T) {
	box := html.Div(css.Style("corner-shape: bevel superellipse(0.1) round square"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	shape, _ := css.ComputedValue(d, box, "corner-shape")
	topLeft, _ := css.ComputedValue(d, box, "corner-top-left-shape")

	assert.Equal(t, "superellipse(0) superellipse(0.1) superellipse(1) superellipse(infinity)", shape)
	assert.Equal(t, "superellipse(0)", topLeft)
}
