package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// TestAPositionedElementInColumnsMovesUnderBoxesThatStandStill takes the box of a button
// in a positioned container with columns, which makes the first column shorter. What is in
// the second stays where it is, but the absolute element in it, placed by the container,
// stands further up.
func TestAPositionedElementInColumnsMovesUnderBoxesThatStandStill(t *testing.T) {
	const sheet = `
		.holder { position: absolute; columns: 2; }
		.inner { display: flex; columns: 2; }
		.flex { display: flex; }
		.out { position: absolute; }
		.contents { display: contents; }
	`
	size := geom.V2(400, 300)
	page := func(class string) (*Document, *Node, *Node, *Node) {
		button, out := element(dom.Button, Class(class), Text("x")), Div(Class("out"))
		beside := Div(Class("flex"), Text("some words"), out)
		d := usualDocument(sheetText(sheet))
		d.Body().Append(Div(Class("holder"), button, Div(Class("inner"), beside)))
		d.Layout(size)

		return d, button, beside, out
	}

	kept, button, beside, out := page("boxed")
	place, was := kept.BorderBox(beside), kept.BorderBox(out)
	button.AddClass("contents")
	kept.Layout(size)
	require.Equal(t, place, kept.BorderBox(beside), "it stands still")

	_, _, _, want := page("contents")
	require.NotEqual(t, was, dom.BorderBoxOf(want))
	assert.Equal(t, dom.BorderBoxOf(want), dom.BorderBoxOf(out))
}
