package dom

import (
	"hash/maphash"
	"iter"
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

// Copy is what a use shows: the element it is of, with what the rules say of it and of what it holds.
// The zero Copy is of a use that shows nothing, as one in what it names.
type Copy struct {
	from *Node
	// said is what the rules say of from and of what it holds, as the text of a style.
	said map[*Node]string
	// held are the copies that the uses in from show. One that is not among them shows nothing.
	held map[*Node]*Copy
	// sum tells what it is of and says from what another does, without going through the copies it holds:
	// uses of uses may hold more than can be gone through.
	sum [2]uint64
}

//nolint:gochecknoglobals // the seeds of Copy.sum, one pair a process
var copySeeds = [2]maphash.Seed{maphash.MakeSeed(), maphash.MakeSeed()}

// NewCopy is a copy of from as it is at version (EditionOf).
func NewCopy(from *Node, version uint64) *Copy {
	c := &Copy{from: from, said: map[*Node]string{}, held: map[*Node]*Copy{}}
	c.count(from, "", [2]uint64{version})

	return c
}

// Say has the rules say said of n, which from is or holds.
func (c *Copy) Say(n *Node, said string) {
	c.said[n] = said
	c.count(n, said, [2]uint64{})
}

// Hold has the use n, which from is or holds, show held.
func (c *Copy) Hold(n *Node, held *Copy) {
	c.held[n] = held
	c.count(n, "", held.sum)
}

// count adds to the sum, in whichever order.
func (c *Copy) count(n *Node, said string, held [2]uint64) {
	for i, seed := range copySeeds {
		var h maphash.Hash
		h.SetSeed(seed)
		maphash.WriteComparable(&h, n)
		maphash.WriteComparable(&h, held)
		h.WriteString(said)
		c.sum[i] += h.Sum64()
	}
}

// Same reports whether c and o are written as one.
func (c *Copy) Same(o *Copy) bool {
	if c == nil || o == nil {
		return c == o
	}

	return c.from == o.from && c.sum == o.sum
}

// SetCopy has the picture that the use n is drawn in show c for it, nil for what n names as it stands
// there. It reports whether that is another than it was: the svg (DrawnBy) is to be painted again then.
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
		drawn.ruled()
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

// Uses goes through the uses that n is or holds.
func Uses(n *Node) iter.Seq[*Node] {
	return func(yield func(*Node) bool) { n.eachUse(yield) }
}

func (n *Node) eachUse(yield func(*Node) bool) bool {
	if IsUse(n) && !yield(n) {
		return false
	}
	for c := range ChildrenOf(n) {
		if !c.IsText() && !c.eachUse(yield) {
			return false
		}
	}

	return true
}

// ShowsMore reports whether n is or holds a use.
func ShowsMore(n *Node) bool {
	for range Uses(n) {
		return true
	}

	return false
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

// IsWithin reports whether n is above, or above holds it at any depth.
func IsWithin(n, above *Node) bool { return n == above || n.isIn(above) }

// DrawingsAt counts the changes, in any tree, of what an svg holds and of what an id may stand for.
func DrawingsAt() [2]uint64 { return [2]uint64{identities.Load(), drawings.Load()} }

// VersionOf tells the drawing of what stands round n from the one before.
func VersionOf(n *Node) uint64 { return versionOf(n) }

// EditionOf is VersionOf without what the rules of the page came to there.
func EditionOf(n *Node) uint64 {
	for p := n; p != nil; p = p.parent {
		if p.tag != Svg {
			continue
		}
		if kept := p.keptPicture(); kept != nil {
			return kept.edited
		}

		return 0
	}

	return drawings.Load()
}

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
	c.attrs, c.classes, c.idHash, c.state = n.attrs, n.classes, n.idHash, n.state&(Empty|Defined)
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
	// names are the ids of those, by what tells one from another.
	names map[copyKey]string
	// in is the one being written, nil outside any.
	in *Copy
	// none is set where a use names what it shows as that stands.
	none bool
}

type copyKey struct {
	from *Node
	sum  [2]uint64
}

// name is the id that c has in the picture, where those that are the same are written once.
func (l *copies) name(c *Copy) string {
	key := copyKey{from: c.from, sum: c.sum}
	if name, had := l.names[key]; had {
		return name
	}
	if l.names == nil {
		l.names = map[copyKey]string{}
	}

	l.all = append(l.all, c)
	l.names[key] = c.from.ID() + ofUse + strconv.Itoa(len(l.all))

	return l.names[key]
}

// shownBy is the copy that the use n shows where it is written, and whether it shows one, or nothing:
// not what it names as that stands.
func (l *copies) shownBy(n *Node) (*Copy, bool) {
	switch {
	case l.none:
		return nil, false
	case l.in != nil:
		return l.in.held[n], true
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
		refs.in.from.writeInto(b, n, refs)
	}
	refs.in = nil
	b.WriteString("</defs>")
}

// written is the value of the attribute a of n in the picture, false for one to leave out.
func (l *refList) written(n *Node, a Attribute) (string, bool) {
	switch a.Name {
	case idAttr:
		if l.in != nil && n == l.in.from {
			return l.name(l.in), true
		}
	case hrefAttr, xlinkHrefAttr:
		if !IsUse(n) {
			break
		}
		if shown, copied := l.shownBy(n); copied {
			if shown == nil || shown.from == nil {
				return "", false
			}

			return "#" + l.name(shown), true
		}
	}

	return a.Value, true
}
