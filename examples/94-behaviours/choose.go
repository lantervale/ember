package main

import (
	"log"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// calling is a hero's class chosen from a list: one element that opens it
// as a select does, its look and its arrow the sheet's.
func calling(doc *ui.Document) *ui.Node {
	class := ui.Element(
		"class-pick",
		ui.ID("class"),
		ui.Class("pick"),
		ui.Attr("aria-label", "Class"),
		ui.Choose(),
		ui.Placeholder("Pick a class"),
		html.Option(ui.Value("warrior"), ui.Text("Warrior")),
		html.Option(ui.Value("mage"), ui.Text("Mage")),
		html.Option(ui.Value("thief"), ui.Text("Thief")),
	)

	say := func() {
		log.Printf("the hero is a %s", doc.Value(class))
	}
	ui.OnChange(say).Apply(class)

	return class
}
