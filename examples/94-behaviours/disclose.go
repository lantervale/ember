package main

import (
	"log"

	"github.com/lantervale/ember/ui"
)

// questing is a quest whose text shows once its title is pressed: one
// element that opens and closes, and the one inside it that does it.
func questing(doc *ui.Document) *ui.Node {
	quest := ui.Element(
		"quest-entry",
		ui.ID("quest"),
		ui.Class("fold"),
		ui.Disclose(),
		ui.Element(
			"quest-title",
			ui.ID("quest-title"),
			ui.Class("fold-title"),
			ui.Discloser(),
			ui.Text("The old well"),
		),
		ui.Element(
			"quest-text",
			ui.Class("fold-text"),
			ui.Text("Bring three buckets of water to the mill."),
		),
	)

	say := func() {
		log.Printf("the quest is open: %t", doc.Open(quest))
	}
	ui.OnToggle(say).Apply(quest)

	return quest
}
