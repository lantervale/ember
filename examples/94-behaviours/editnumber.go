package main

import (
	"log"

	"github.com/lantervale/ember/ui"
)

// pricing is a price typed or stepped by the arrows and the wheel: one
// element that holds a line of text of type number.
func pricing(doc *ui.Document) *ui.Node {
	price := ui.Element(
		"price-tag",
		ui.ID("price"),
		ui.Class("tag"),
		ui.Attr("aria-label", "Price"),
		ui.EditLine(),
		ui.Type("number"),
		ui.Attr("min", "0"),
		ui.Attr("max", "100"),
		ui.Attr("step", "5"),
		ui.Value("15"),
	)

	say := func() {
		log.Printf("the price is %s embers", doc.Value(price))
	}
	ui.OnChange(say).Apply(price)

	return price
}
