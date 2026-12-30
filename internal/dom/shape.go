package dom

import "github.com/lantervale/ember/internal/computed"

// SetShape has the picture that the shape n is drawn in give it text, declarations over its own
// attributes and style, "" for none. set are the properties that the rules of the page say of n. It
// reports whether that is another text than it was: the svg (DrawnBy) is to be painted again then.
func SetShape(n *Node, set computed.ShapeSet, text string) bool {
	kept := n.keptPicture()
	if kept == nil {
		if set == 0 && text == "" {
			return false
		}
		n.pipe.keepsPicture(true)
		kept = n.pipe.rare.picture
	}

	kept.shapeSet = set
	if kept.shape == text {
		return false
	}
	kept.shape = text
	if drawn := n.drawnBy(); drawn != nil {
		drawn.ruled()
	}

	return true
}

// SaidOfShape are the properties that the rules of the page say of n, as SetShape was told.
func SaidOfShape(n *Node) computed.ShapeSet {
	if kept := n.keptPicture(); kept != nil {
		return kept.shapeSet
	}

	return 0
}

// IsSaidOf reports whether the rules of the page say something of n or of what it holds, where that
// stands.
func IsSaidOf(n *Node) bool {
	if n.shape() != "" {
		return true
	}
	for c := range ChildrenOf(n) {
		if IsSaidOf(c) {
			return true
		}
	}

	return false
}

// IsShape reports whether n is an element of SVG that an svg above it draws.
func IsShape(n *Node) bool { return OfSVG(n) && n.drawnBy() != nil }

// DrawnBy is the outermost svg above n, whose picture has n in it, nil for none.
func DrawnBy(n *Node) *Node { return n.drawnBy() }

func (n *Node) drawnBy() *Node {
	var drawn *Node
	for p := n.parent; p != nil; p = p.parent {
		if p.tag == Svg {
			drawn = p
		}
	}

	return drawn
}

func (n *Node) shape() string {
	if kept := n.keptPicture(); kept != nil {
		return kept.shape
	}

	return ""
}
