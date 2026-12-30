package dom

import "strings"

// Drew is the element that stands at place in the picture the svg n shows, in the order the picture
// has them, n's own the first: one of those n holds, and nil for one that is lent to it.
func Drew(n *Node, place int) *Node {
	if n.tag != Svg || n.count == 0 || place <= 0 {
		return nil
	}

	left := place - n.drawing().lentElements
	if left <= 0 {
		return nil
	}

	return n.written(&left)
}

// written is the element that left more start before under n, as writeInto writes them.
func (n *Node) written(left *int) *Node {
	for c := range ChildrenOf(n) {
		if c.IsText() || !isXMLName(c.TagName()) {
			continue
		}
		if *left--; *left == 0 {
			return c
		}
		if found := c.written(left); found != nil {
			return found
		}
	}

	return nil
}

// elementsIn is how many elements start in markup, whose text has no < of its own.
func elementsIn(markup string) int {
	return strings.Count(markup, "<") - strings.Count(markup, "</")
}
