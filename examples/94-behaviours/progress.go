package main

import "github.com/lantervale/ember/ui"

// loading is a bar at two fifths: one element that says how far it is,
// its fill sized by the sheet from its value.
func loading(*ui.Document) *ui.Node {
	return ui.Element(
		"load-bar",
		ui.ID("loading"),
		ui.Class("load"),
		ui.Attr("aria-label", "Loading"),
		ui.ShowProgress(),
		ui.Value("40"),
		ui.Attr("max", "100"),
		ui.Element("load-fill", ui.Class("load-fill")),
	)
}
