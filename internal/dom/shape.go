package dom

// SetShape has the picture that the element n is drawn in give it said, declarations over its own
// attributes and style: what the rules of the page say of it, "" for nothing.
func SetShape(n *Node, said string) {
	kept := n.keptPicture()
	if kept == nil && said == "" || kept != nil && kept.shape == said {
		return
	}
	n.pipe.keepsPicture(true)
	n.pipe.rare.picture.shape = said

	var drawn *Node
	for p := n.parent; p != nil; p = p.parent {
		if p.tag == Svg {
			drawn = p
		}
	}
	if drawn != nil {
		drawn.redrawn()
	}
}

func (n *Node) shape() string {
	if kept := n.keptPicture(); kept != nil {
		return kept.shape
	}

	return ""
}
