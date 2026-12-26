package main

import (
	"log"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// setting is a line of a settings screen: a click anywhere on it checks
// the box at its end, as a label does.
func setting(doc *ui.Document) *ui.Node {
	box := ui.Element(
		"check-box",
		ui.ID("fullscreen"),
		ui.Class("box"),
		ui.Check(),
	)

	say := func() {
		log.Printf("fullscreen: %t", doc.Checked(box))
	}
	ui.OnChange(say).Apply(box)

	words := html.Span(
		ui.Class("name"),
		ui.Text("Fullscreen"),
	)

	return ui.Element(
		"setting-row",
		ui.ID("row"),
		ui.Class("setting"),
		ui.Labels(),
		words,
		box,
	)
}
