package dom

import (
	"iter"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// What a use shows is a copy that stands alone: a rule of the page is said of it where all the rule
// names is in the copy, and it inherits from the use. The cascade works that out (SetCopy), and each
// picture has its copies written after what it holds, under ids of their own.

// useElement is the name of the element that shows another, and hrefAttr and xlinkHrefAttr those of
// the attributes that name it.
const (
	useElement    = "use"
	hrefAttr      = "href"
	xlinkHrefAttr = "xlink:href"
)

// ofUse stands in the id of a copy, after that of what it is of.
const ofUse = "-of-use-"

// Copy is what a use shows.
type Copy struct {
	// From is the element it is of, nil for a use that shows nothing, as one in what it names.
	From *Node
	// Version is that of From (VersionOf) where another svg holds it, whose changes are not the use's own.
	Version uint64
	// Said is what the rules say of From and of what it holds, as the text of a style.
	Said map[*Node]string
	// Held are the copies that the uses in From show. One that is not among them shows nothing.
	Held map[*Node]*Copy
}

// Same reports whether c and o are written as one.
func (c *Copy) Same(o *Copy) bool {
	if c == o {
		return true
	}
	if c == nil || o == nil || c.From != o.From || c.Version != o.Version || !maps.Equal(c.Said, o.Said) {
		return false
	}

	return maps.EqualFunc(c.Held, o.Held, (*Copy).Same)
}

// SetCopy has the picture that the use n is drawn in show c for it, nil for what n names as it stands
// there. It reports whether that is another than it was.
func SetCopy(n *Node, c *Copy) bool {
	kept := n.keptPicture()
	if kept == nil {
		if c == nil {
			return false
		}
		n.pipe.keepsPicture(true)
		kept = n.pipe.rare.picture
	}
	if kept.copied.Same(c) {
		return false
	}

	kept.copied = c
	if drawn := n.drawnBy(); drawn != nil {
		drawn.redrawn()
	}

	return true
}

// CopyOf is what SetCopy had the use n show.
func CopyOf(n *Node) *Copy {
	if kept := n.keptPicture(); kept != nil {
		return kept.copied
	}

	return nil
}

// Uses goes through the uses under n.
func Uses(n *Node) iter.Seq[*Node] {
	return func(yield func(*Node) bool) { n.eachUse(yield) }
}

func (n *Node) eachUse(yield func(*Node) bool) bool {
	for c := range ChildrenOf(n) {
		if c.IsText() {
			continue
		}
		if IsUse(c) && !yield(c) || !c.eachUse(yield) {
			return false
		}
	}

	return true
}

// ShowsMore reports whether a use stands in n, or is n.
func ShowsMore(n *Node) bool {
	for range Uses(n) {
		return true
	}

	return IsUse(n)
}

// IsUse reports whether n is an element of SVG that shows another.
func IsUse(n *Node) bool { return n.is == inSVG && n.TagName() == useElement }

// UsedBy is the element of SVG that the use n names, the first of its id in the page, and nil for none.
func UsedBy(n *Node) *Node {
	id := n.usedID()
	if id == "" {
		return nil
	}

	from := lendingOf(n.top()).ids[id]
	if from == nil || from.is != inSVG {
		return nil
	}

	return from
}

func (n *Node) usedID() string {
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

// IsIn reports whether above holds n, at any depth.
func IsIn(n, above *Node) bool { return n.isIn(above) }

// SameDrawing reports whether one svg draws the elements a and b.
func SameDrawing(a, b *Node) bool { return a.drawnBy() == b.drawnBy() }

// DrawingsAt counts the changes, in any tree, of what an svg holds and of what an id may stand for.
func DrawingsAt() [2]uint64 { return [2]uint64{identities.Load(), drawings.Load()} }

// VersionOf tells what the svg round n holds from what it held before.
func VersionOf(n *Node) uint64 { return versionOf(n) }

// Apart is a copy of n, and of the elements it holds, that stands alone: for a selector it has nothing
// above it and nothing beside it, and it is the root of no page. of has the element that each is of.
func Apart(n *Node) (*Node, map[*Node]*Node) {
	of := map[*Node]*Node{}
	alone := n.apart(of)
	NewOfKind(KindFragment, "", "").linkLast(alone)

	return alone, of
}

func (n *Node) apart(of map[*Node]*Node) *Node {
	c := NewElementNS(NamespaceOf(n), n.TagName())
	c.attrs, c.classes, c.idHash, c.state = n.attrs, n.classes, n.idHash, n.state&Empty
	of[c] = n
	for held := range ChildrenOf(n) {
		if !held.IsText() {
			c.linkLast(held.apart(of))
		}
	}

	return c
}

// copies are those a picture has.
type copies struct {
	all []*Copy
	// in is the one being written, nil outside any.
	in *Copy
	// none is set where a use names what it shows as that stands.
	none bool
}

// name is the id that c has in the picture, where those that are the same are written once.
func (l *copies) name(c *Copy) string {
	at := slices.IndexFunc(l.all, c.Same)
	if at < 0 {
		at = len(l.all)
		l.all = append(l.all, c)
	}

	return c.From.ID() + ofUse + strconv.Itoa(at+1)
}

// shownBy is the copy that the use n shows where it is written, and whether it shows one, or nothing:
// not what it names as that stands.
func (l *copies) shownBy(n *Node) (*Copy, bool) {
	switch {
	case l.none:
		return nil, false
	case l.in != nil:
		return l.in.Held[n], true
	}
	c := CopyOf(n)

	return c, c != nil
}

// writeCopies writes the copies that what was written of the svg n shows, and those they show.
func (n *Node) writeCopies(b *strings.Builder, refs *refList) {
	if len(refs.all) == 0 {
		return
	}

	b.WriteString("<defs>")
	for at := 0; at < len(refs.all); at++ {
		refs.in = refs.all[at]
		refs.in.From.writeInto(b, n, refs)
	}
	refs.in = nil
	b.WriteString("</defs>")
}

// written is the value of the attribute a of n in the picture, false for one to leave out.
func (l *refList) written(n *Node, a Attribute) (string, bool) {
	switch a.Name {
	case idAttr:
		if l.in != nil && n == l.in.From {
			return l.name(l.in), true
		}
	case hrefAttr, xlinkHrefAttr:
		if !IsUse(n) {
			break
		}
		if shown, copied := l.shownBy(n); copied {
			if shown == nil || shown.From == nil {
				return "", false
			}

			return "#" + l.name(shown), true
		}
	}

	return a.Value, true
}
