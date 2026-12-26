package main

import (
	"embed"
	"fmt"
	"log"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

//go:embed behaviours.css panel.png
var sheets embed.FS

// press is a card bought by a click, Enter or Space: one element with
// parts in it, which presses as a button does.
func press(*ui.Document) *ui.Node {
	owned := 0
	count := html.Span(
		ui.Class("count"),
		ui.Text("none yet"),
	)

	buy := func() {
		owned++
		count.SetText(fmt.Sprintf("%d owned", owned))
		log.Printf("bought a lantern, %d owned", owned)
	}

	return ui.Element(
		"shop-card",
		ui.ID("lantern"),
		ui.Class("card"),
		ui.Press(),
		ui.OnClick(buy),
		html.Span(
			ui.Class("name"),
			ui.Text("Lantern"),
		),
		html.Span(
			ui.Class("price"),
			ui.Text("12 embers"),
		),
		count,
	)
}
