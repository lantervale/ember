package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

func TestACornerShorthandComputes(t *testing.T) {
	box := ui.Div(ui.Style("font-size: 16px; corner: 3% 5rem superellipse(0.4)"))
	d := ui.NewDocument()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	corner, _ := d.ComputedValue(box, "corner")

	assert.Equal(t, "superellipse(0.4) 3% 80px", corner)
}
