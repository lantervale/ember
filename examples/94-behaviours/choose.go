package main

import (
	"log"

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
		offered("warrior", "Warrior"),
		offered("mage", "Mage"),
		offered("thief", "Thief"),
	)

	say := func() {
		log.Printf("the hero is a %s", doc.Value(class))
	}
	ui.OnChange(say).Apply(class)

	return class
}

// offered is one class of the list.
func offered(value, name string) *ui.Node {
	return ui.Element(
		"class-name",
		ui.Option(),
		ui.Value(value),
		ui.Text(name),
	)
}
