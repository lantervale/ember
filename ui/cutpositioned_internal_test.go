package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

func TestAPositionedElementAfterTheLastBlockOfAnInlineHasAPlace(t *testing.T) {
	d := usualDocument(sheetText(`.out { position: absolute; width: 30px; height: 10px }`))
	block, placed := Div(Text("a block")), Div(Class("out"))
	d.Body().Append(Span(block, placed))
	d.Layout(geom.V2(400, 300))

	below := block.Box().Y + block.Box().H
	assert.Equal(t, geom.Rect{X: block.Box().X, Y: below, W: 30, H: 10}, placed.Box())
}
