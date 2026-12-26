package main

import (
	"fmt"
	"log"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// volume is a volume bar dragged or stepped by the arrows: one element
// whose fill the program sets to its value, which holds a number as a
// range input does.
func volume(doc *ui.Document) *ui.Node {
	fill := html.Span(
		ui.Class("fill"),
		css.Style("width: 70%"),
	)

	bar := ui.Element(
		"volume-bar",
		ui.ID("volume"),
		ui.Class("volume"),
		ui.Attr("aria-label", "Volume"),
		ui.Range(),
		ui.Value("70"),
		fill,
	)

	show := func() {
		css.SetStyle(fill, fmt.Sprintf("width: %s%%", doc.Value(bar)))
	}
	ui.OnInput(show).Apply(bar)

	say := func() {
		log.Printf("the volume is %s", doc.Value(bar))
	}
	ui.OnChange(say).Apply(bar)

	return bar
}
