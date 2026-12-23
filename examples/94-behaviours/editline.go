package main

import (
	"log"

	"github.com/lantervale/ember/ui"
)

// naming is a name tag written on in place: one element that holds a line
// of text as a text input does.
func naming(doc *ui.Document) *ui.Node {
	tag := ui.Element(
		"name-tag",
		ui.ID("tag"),
		ui.Class("tag"),
		ui.Attr("aria-label", "Lantern's name"),
		ui.EditLine(),
		ui.Value("Ember of dawn"),
		ui.Placeholder("Name your lantern"),
		ui.Attr("maxlength", "24"),
	)

	say := func() {
		log.Printf("the lantern is named %q", doc.Value(tag))
	}
	ui.OnChange(say).Apply(tag)

	return tag
}
