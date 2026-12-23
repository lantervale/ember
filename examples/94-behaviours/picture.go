package main

import "github.com/lantervale/ember/ui"

// framing is a frame hung on the wall: one element that shows the picture
// its src names, three times its size by its style.
func framing(*ui.Document) *ui.Node {
	return ui.Element(
		"wall-frame",
		ui.ID("frame"),
		ui.Class("frame"),
		ui.ShowPicture(),
		ui.Attr("src", "panel.png"),
		ui.Attr("alt", "A framed panel"),
	)
}
