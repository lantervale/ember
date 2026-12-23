package main

import (
	"log"
	"strings"

	"github.com/lantervale/ember/ui"
)

// noting is a page of a quest log written on in place: one element that
// holds text of several lines as a textarea does.
func noting(doc *ui.Document) *ui.Node {
	page := ui.Element(
		"log-page",
		ui.ID("page"),
		ui.Class("page"),
		ui.Attr("aria-label", "Notes"),
		ui.EditText(),
		ui.Value("Find the old well.\nBring a rope."),
		ui.Placeholder("Write a note"),
	)

	say := func() {
		lines := strings.Count(doc.Value(page), "\n") + 1
		log.Printf("the page holds %d lines", lines)
	}
	ui.OnChange(say).Apply(page)

	return page
}
