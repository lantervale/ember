package ui

// PreventClick keeps the pointer's release that the Document is about to see from being a click:
// nothing is pressed, ticked, opened, chosen or sent by it, and no Clicked goes out. It holds for
// the next frame the Document handles its input in, and for no other.
//
// It is for a program that hears of a release before the Document does, as a browser asks a
// page's scripts first whether the click stands. The press has given the focus already.
func (d *Document) PreventClick() { d.clickPrevented = true }
