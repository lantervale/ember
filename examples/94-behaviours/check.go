package main

import (
	"log"

	"github.com/lantervale/ember/ui"
)

// check is a torch lit and put out by a click or Space: one element with
// parts in it, checked as a checkbox is.
func check(doc *ui.Document) *ui.Node {
	flame := ui.Span(ui.Class("flame"))
	name := ui.Span(
		ui.Class("name"),
		ui.Text("Torch"),
	)
	state := ui.Span(
		ui.Class("count"),
		ui.Text("lit"),
	)

	torch := ui.Element(
		"torch-toggle",
		ui.ID("torch"),
		ui.Class("torch"),
		ui.Check(),
		ui.Checked(true),
		flame,
		name,
		state,
	)

	say := func() {
		word := "out"
		if doc.Checked(torch) {
			word = "lit"
		}

		state.SetText(word)
		log.Printf("the torch is %s", word)
	}
	ui.OnChange(say).Apply(torch)

	return torch
}
