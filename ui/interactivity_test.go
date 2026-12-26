package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestInteractivityIsAutoOrInertAndInherits(t *testing.T) {
	inner := html.Span()
	outer := html.Div(css.Style("interactivity: INERT"), inner)
	plain := html.Div(css.Style("interactivity: none"))
	d := usual.Document()
	d.Body().Append(outer, plain)
	d.Layout(geom.V2(800, 600))

	own, _ := css.ComputedValue(d, outer, "interactivity")
	inherited, _ := css.ComputedValue(d, inner, "interactivity")
	initial, _ := css.ComputedValue(d, plain, "interactivity")

	assert.Equal(t, "inert", own)
	assert.Equal(t, "inert", inherited, "it inherits")
	assert.Equal(t, "auto", initial, "none is no value of it")
}
