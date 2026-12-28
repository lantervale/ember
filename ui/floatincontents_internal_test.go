package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestAFloatInAnAbsoluteElementOfNoBoxIsPlaced holds a float in a span, through an element
// whose position says nothing, as display: contents leaves it no box.
func TestAFloatInAnAbsoluteElementOfNoBoxIsPlaced(t *testing.T) {
	d := usualDocument(sheetText(`
		.without { display: contents; position: absolute; }
		.float { float: left; width: 30px; height: 10px; }
	`))
	float := Div(Class("float"))
	d.Body().Append(Div(Span(Div(Class("without"), float), Text("words"))))
	d.Layout(geom.V2(400, 300))

	assert.Equal(t, geom.Rect{X: 8, Y: 8, W: 30, H: 10}, d.BorderBox(float))
}
