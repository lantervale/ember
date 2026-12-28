package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui/style"
)

func TestAGridPlacesItsChildrenInRowsOfColumns(t *testing.T) {
	a, b, c := chip(20, 10), chip(40, 10), chip(30, 16)
	g := kit.Grid(2, a, b, c)
	d := laidOut(g)
	assert.Equal(t, d.BorderBox(a).Y, d.BorderBox(b).Y, "a and b share the first row")
	assert.Equal(t, d.BorderBox(a).X, d.BorderBox(c).X, "c starts the second row")
	assert.Equal(t, d.BorderBox(a).X+30+4, d.BorderBox(b).X,
		"the first column is as wide as its widest cell, then the gap")
	assert.Equal(t, d.BorderBox(a).Y+10+4, d.BorderBox(c).Y)
	assert.Empty(t, d.Warnings())
}

func TestColumnsSetTheTracks(t *testing.T) {
	name, value := kit.Label("name"), html.Div()
	g := kit.Grid(2, css.Style("width: 200px"), kit.Columns(style.TrackOf(style.MaxContent), style.Fr(1)), name, value)
	laidOut(g)
	assert.Equal(t, dom.BorderBoxOf(g).X+200, dom.BorderBoxOf(value).X+dom.BorderBoxOf(value).W,
		"the value takes the room left")
	assert.Equal(t, dom.BorderBoxOf(name).X+dom.BorderBoxOf(name).W+4, dom.BorderBoxOf(value).X)
}

func TestAGridTakesGapAndPadding(t *testing.T) {
	a, b := chip(20, 10), chip(20, 10)
	g := kit.Grid(2, kit.Gap(10), kit.Padding(5), a, b)
	laidOut(g)
	assert.Equal(t, dom.BorderBoxOf(g).X+5, dom.BorderBoxOf(a).X)
	assert.Equal(t, dom.BorderBoxOf(a).X+20+10, dom.BorderBoxOf(b).X)
}
