package dom

import "strings"

// What a use shows is a copy that stands alone: what the rules of the page say of the element it is
// taken from is not said of the copy. An element that is only ever shown by a use is written without
// them where it stands, and one that shows itself too is written a second time, for the uses.

// useElement is the name of the element that shows another, and hrefAttr and xlinkHrefAttr those of
// the attributes that name it.
const (
	useElement    = "use"
	hrefAttr      = "href"
	xlinkHrefAttr = "xlink:href"
)

// ofUse ends the id of an element that is written a second time.
const ofUse = "-of-use"

// uses is how the elements that uses show are written in a picture.
type uses struct {
	// alone are those written without what the rules say of them and of what they hold.
	alone map[*Node]bool
	// again are the ids of those written a second time.
	again map[string]bool
	// second is the one whose second writing is under way.
	second *Node
}

// content is what the svg n holds, as XML, and what that refers to.
func (n *Node) content() (string, *refList) {
	text, refs := n.contentWith(uses{})
	if !refs.ruled || len(refs.used) == 0 {
		return text, refs
	}

	shown := uses{alone: map[*Node]bool{}, again: map[string]bool{}}
	var again []*Node
	for id := range refs.used {
		from := n.holds(id)
		switch {
		case from == nil:
		case from.showsByUseAlone(n):
			shown.alone[from] = true
		default:
			shown.again[id] = true
		}
	}
	for _, id := range refs.ids {
		if shown.again[id] {
			again = append(again, n.holds(id))
		}
	}

	return n.contentWith(shown, again...)
}

// contentWith is content written as shown says, with the elements of again after it, where an id that
// the picture has twice stands for the first.
func (n *Node) contentWith(shown uses, again ...*Node) (string, *refList) {
	var b strings.Builder
	refs := &refList{uses: shown}
	for c := range ChildrenOf(n) {
		c.writeInto(&b, n, refs)
	}
	if len(again) == 0 {
		return b.String(), refs
	}

	b.WriteString("<defs>")
	for _, from := range again {
		refs.second = from
		from.writeAlone(&b, n, refs)
	}
	b.WriteString("</defs>")
	refs.second = nil

	return b.String(), refs
}

// writeAlone is writeInto without what the rules say.
func (n *Node) writeAlone(b *strings.Builder, parent *Node, refs *refList) {
	within := refs.isAlone
	refs.isAlone = true
	n.writeInto(b, parent, refs)
	refs.isAlone = within
}

// holds is the first element under n of that id, nil for none.
func (n *Node) holds(id string) *Node {
	for c := range ChildrenOf(n) {
		if c.IsText() {
			continue
		}
		if c.ID() == id {
			return c
		}
		if found := c.holds(id); found != nil {
			return found
		}
	}

	return nil
}

// showsByUseAlone reports whether n, in svg, stands where nothing is drawn: it is a symbol, or in
// one, or in defs.
func (n *Node) showsByUseAlone(svg *Node) bool {
	for ; n != svg; n = n.parent {
		if name := n.TagName(); name == "symbol" || name == "defs" {
			return true
		}
	}

	return false
}

// written is the value of the attribute a of n in the picture: the id of an element written a second
// time is another there, which the uses name.
func (l *refList) written(n *Node, a Attribute) string {
	switch a.Name {
	case idAttr:
		if n == l.second {
			return a.Value + ofUse
		}
	case hrefAttr, xlinkHrefAttr:
		id, inPage := strings.CutPrefix(strings.TrimSpace(a.Value), "#")
		if inPage && l.again[id] && n.TagName() == useElement {
			return "#" + id + ofUse
		}
	}

	return a.Value
}
