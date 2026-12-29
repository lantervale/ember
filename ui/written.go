package ui

// AttributeWritten is an attribute that the Document wrote on Node, or took off it, by itself:
// open on a details that a person opened, style on an element resized by its corner. Was is its
// value before, and Had whether it was there; what it is now, Node says. It is sent only where
// Node, or something above it, has a callback for it (OnAttributeWritten).
type AttributeWritten struct {
	Node *Node
	Name string
	Was  string
	Had  bool
}

// OnAttributeWritten runs fn after each AttributeWritten on the element or below it, as a program
// that shows a page has to tell its scripts of what they did not write.
func OnAttributeWritten[F Handler](fn F) Arg { return on(EventAttributeWritten, fn) }

// writeAttribute gives n the attribute name of that value, and tells of it.
func (d *Document) writeAttribute(n *Node, name, value string) {
	was, had := n.Attr(name)
	if had && was == value {
		return
	}

	n.SetAttr(name, value)
	d.written(n, name, was, had)
}

// markOpen has n say by its open attribute whether it is open, and tells of a change. One that
// says so already keeps the value it was written with.
func (d *Document) markOpen(n *Node, open bool) {
	const name = "open"

	was, had := n.Attr(name)
	switch {
	case had == open:
		return
	case open:
		n.SetAttr(name, "")
	default:
		n.RemoveAttr(name)
	}
	d.written(n, name, was, had)
}

func (d *Document) written(n *Node, name, was string, had bool) {
	if !heardAbove(n, EventAttributeWritten) {
		return
	}

	d.events = append(d.events, AttributeWritten{
		Node: n,
		Name: name,
		Was:  was,
		Had:  had,
	})
}
