package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

func TestInteractivityIsAutoOrInertAndInherits(t *testing.T) {
	inner := ui.Span()
	outer := ui.Div(ui.Style("interactivity: INERT"), inner)
	plain := ui.Div(ui.Style("interactivity: none"))
	d := ui.NewDocument()
	d.Body().Append(outer, plain)
	d.Layout(geom.V2(800, 600))

	own, _ := d.ComputedValue(outer, "interactivity")
	inherited, _ := d.ComputedValue(inner, "interactivity")
	initial, _ := d.ComputedValue(plain, "interactivity")

	assert.Equal(t, "inert", own)
	assert.Equal(t, "inert", inherited, "it inherits")
	assert.Equal(t, "auto", initial, "none is no value of it")
}
