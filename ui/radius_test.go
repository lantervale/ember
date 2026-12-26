package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestAnEllipticalRadiusComputes(t *testing.T) {
	box := html.Div(css.Style("font-size: 40px; border-radius: 5em / 1px 2% 3px 4%"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	radius, _ := css.ComputedValue(d, box, "border-radius")
	corner, _ := css.ComputedValue(d, box, "border-top-right-radius")

	assert.Equal(t, "200px / 1px 2% 3px 4%", radius)
	assert.Equal(t, "200px 2%", corner)
}
