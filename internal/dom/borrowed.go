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
	// round are the uses that show, in the end, what they stand in.
	round map[*Node]bool
}

// content is what the svg n holds, as XML, and what that refers to.
func (n *Node) content() (string, *refList) {
	text, refs := n.contentWith(uses{})
	if !refs.ruled || len(refs.used) == 0 {
		return text, refs
	}

	ids := map[string]*Node{}
	n.nameIn(ids)
	shown := uses{alone: map[*Node]bool{}, again: map[string]bool{}, round: map[*Node]bool{}}
	var again []*Node
	for _, id := range refs.ids {
		from := ids[id]
		if from == nil || !refs.used[id] {
			continue
		}
		if from.showsByUseAlone(n) {
			shown.alone[from] = true
			continue
		}
		shown.again[id] = true
		again = append(again, from)
	}
	for _, from := range again {
		for use := range from.usesIn {
			shown.round[use] = use.comesRound(use, ids, map[*Node]bool{})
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

// nameIn puts the elements under n in ids, of two of an id the first.
func (n *Node) nameIn(ids map[string]*Node) {
	for c := range ChildrenOf(n) {
		if c.IsText() {
			continue
		}
		if id := c.ID(); ids[id] == nil {
			ids[id] = c
		}
		c.nameIn(ids)
	}
}

// usesIn calls yield with n and each element under it that is a use, until it returns false.
func (n *Node) usesIn(yield func(*Node) bool) {
	n.eachUse(yield)
}

func (n *Node) eachUse(yield func(*Node) bool) bool {
	if n.IsText() {
		return true
	}
	if n.TagName() == useElement && !yield(n) {
		return false
	}
	for c := range ChildrenOf(n) {
		if !c.eachUse(yield) {
			return false
		}
	}

	return true
}

// comesRound reports whether what use shows, or what the uses in that show, holds n. The elements in
// seen were asked before.
func (n *Node) comesRound(use *Node, ids map[string]*Node, seen map[*Node]bool) bool {
	from := ids[shownBy(use)]
	if from == nil || seen[from] {
		return false
	}
	seen[from] = true
	if n.isIn(from) {
		return true
	}
	for held := range from.usesIn {
		if n.comesRound(held, ids, seen) {
			return true
		}
	}

	return false
}

// shownBy is the id of what the use n shows, "" for none in the page.
func shownBy(n *Node) string {
	for _, a := range n.attrs {
		if a.Name != hrefAttr && a.Name != xlinkHrefAttr {
			continue
		}
		if id, inPage := idIn(a.Value); inPage {
			return id
		}
	}

	return ""
}

// idIn is the id that address names in its own page, and whether it does.
func idIn(address string) (string, bool) { return strings.CutPrefix(strings.TrimSpace(address), "#") }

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
// time is another there, which the uses name. One that comes round to what it stands in names it as it
// was, but in a second writing: there the round is of second ones.
func (l *refList) written(n *Node, a Attribute) string {
	switch a.Name {
	case idAttr:
		if n == l.second {
			return a.Value + ofUse
		}
	case hrefAttr, xlinkHrefAttr:
		id, inPage := idIn(a.Value)
		round := l.round[n] && l.second == nil
		if inPage && l.again[id] && n.TagName() == useElement && !round {
			return "#" + id + ofUse
		}
	}

	return a.Value
}
