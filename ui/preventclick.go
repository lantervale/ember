package ui

// PreventClick keeps the pointer's release that the Document is about to see from being a click:
// nothing is pressed, ticked, opened, chosen or sent by it, and no Clicked goes out. In a page for
// browsers it dismisses no popover either. It holds for the next frame the Document handles its
// input in, and for no other.
//
// It is for a program that hears of a release before the Document does, as a browser asks a
// page's scripts first whether the click stands. The press has given the focus already.
func (d *Document) PreventClick() { d.clickPrevented = true }

// MarkChanged has n count as a control that a person changed, for :user-valid and :user-invalid:
// after a PreventClick, where the program ticked the checkbox itself. A press or a key that the
// Document acts on marks it without this.
func (d *Document) MarkChanged(n *Node) {
	if d.machine(n) != nil {
		use(n, changed, 0)
	}
}
