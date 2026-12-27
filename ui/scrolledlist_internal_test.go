package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

func TestAScrollerThatLeftIsLetGoThoughNothingAsksForTheList(t *testing.T) {
	list := Div(styleText("overflow: auto; height: 100px"), Div(styleText("height: 900px")))
	d := usualDocument()
	d.Body().Append(list)
	d.Layout(geom.V2(400, 300))
	d.SetScroll(list, geom.V2(0, 20))
	d.SetScroll(list, geom.V2(0, 40))
	assert.Equal(t, []*Node{list}, d.moved, "listed once")

	d.Body().Remove(list)
	d.stepScrolls()
	assert.Empty(t, d.moved)
	assert.False(t, dom.Data(list).Moved())

	d.Body().Append(list)
	d.Layout(geom.V2(400, 300))
	d.SetScroll(list, geom.V2(0, 60))
	assert.Equal(t, []*Node{list}, d.moved, "listed again once it is back and scrolls")
}
