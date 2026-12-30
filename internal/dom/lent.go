package dom

import (
	"slices"
	"strings"
	"sync/atomic"
)

// What an svg refers to may stand anywhere in the page: a symbol in a sheet of icons, a
// gradient in another drawing. It is lent to the picture, written ahead of what the svg holds,
// so that of two elements of an id the page's first is taken, as in a browser. The root of
// the tree lists the svgs that borrow, and FollowLent has those written again whose loan is
// another now.

// identities counts the changes, in any tree, that may give an id another element, and
// drawings those of what an svg holds or is.
//
//nolint:gochecknoglobals // a node knows no document of its own to count in
var identities, drawings atomic.Uint64

// borrowed is what an id stood for when an svg was drawn with it.
type borrowed struct {
	id string
	// from is the element, nil where the page had none, and version its drawing's then.
	from    *Node
	version uint64
}

// lending is what the root of a tree keeps for the svgs that borrow.
type lending struct {
	borrowers []*Node
	// ids are the elements of the tree by their id, as identities was at.
	ids map[string]*Node
	at  uint64
	// followed are identities and drawings when the borrowers were last gone through.
	followed [2]uint64
}

func (n *Node) top() *Node {
	for n.parent != nil {
		n = n.parent
	}

	return n
}

// lendingOf is what root keeps for its borrowers, its ids as they are now.
func lendingOf(root *Node) *lending {
	root.pipe.keepsInner(true)
	kept := root.pipe.rare.inner
	if kept.lending == nil {
		kept.lending = &lending{}
	}

	l := kept.lending
	if now := identities.Load(); l.ids == nil || l.at != now {
		l.ids, l.at = map[string]*Node{}, now
		l.identify(root)
	}

	return l
}

func (l *lending) identify(n *Node) {
	if n.idHash != 0 {
		if id := n.ID(); l.ids[id] == nil {
			l.ids[id] = n
		}
	}
	for c := range ChildrenOf(n) {
		if !c.IsText() {
			l.identify(c)
		}
	}
}

// lent is what the svg n borrows, as the text of its picture has it, "" for nothing. n is then
// listed, to be written again once that changes.
func (n *Node) lent() string {
	if n.count == 0 {
		return ""
	}
	drawn := n.drawing()
	own := &refList{copies: copies{none: true}}
	own.addOf(n)
	for _, id := range drawn.refs {
		own.add(id)
		if drawn.used[id] {
			own.addUsed(id)
		}
	}
	drawn.borrowed = nil
	if len(own.ids) == 0 {
		return ""
	}

	root := n.top()
	l := lendingOf(root)
	if drawn.listedBy != root {
		drawn.listedBy = root
		l.borrowers = append(l.borrowers, n)
	}

	return n.borrow(l, own)
}

// borrowsElsewhere reports whether the picture of the svg n was written under another root
// than it stands under now: what holds it moved, which marks nothing on n itself.
func (n *Node) borrowsElsewhere() bool {
	drawn := n.pipe.rare.picture.drawing

	return drawn != nil && drawn.listedBy != nil && drawn.listedBy != n.top()
}

// borrow writes what refs and what they lead to stand for elsewhere in the page.
func (n *Node) borrow(l *lending, refs *refList) string {
	drawn := n.drawing()
	texts := map[*Node]string{}
	var lent []*Node
	for at := 0; at < len(refs.ids); at++ {
		id := refs.ids[at]
		from := l.ids[id]
		drawn.borrowed = append(drawn.borrowed, borrowed{id: id, from: from, version: versionOf(from)})
		if from == nil || !n.takes(from) {
			continue
		}

		var b strings.Builder
		refs.plain = refs.used[id]
		from.writeInto(&b, n, refs)
		refs.plain = false
		texts[from] = b.String()
		lent = append(lent, from)
	}
	if len(lent) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("<defs>")
	for _, from := range lent {
		within := slices.ContainsFunc(lent, from.isIn)
		if !within {
			b.WriteString(texts[from])
		}
	}
	b.WriteString("</defs>")

	return b.String()
}

// takes reports whether the svg n can be lent from: an element of SVG that n does not hold,
// nor stands in.
func (n *Node) takes(from *Node) bool {
	return NamespaceOf(from) == namespaceSVG && from != n && !from.isIn(n) && !n.isIn(from)
}

// versionOf tells one drawing of what stands round n from the next: the version of the svg n
// is, or is in. Outside any, each change makes another.
func versionOf(n *Node) uint64 {
	if n == nil {
		return 0
	}
	for ; n != nil; n = n.parent {
		if n.tag != Svg {
			continue
		}
		if kept := n.keptPicture(); kept != nil {
			return kept.version
		}

		return 0
	}

	return drawings.Load()
}

// FollowLent marks to be drawn again, in the tree n stands in, each svg that borrows from
// elsewhere in it, once what it borrowed changed, or its id stands for another element. It is
// for the Document, ahead of a frame's styles.
func FollowLent(n *Node) {
	root := n.top()
	if root.pipe.rare == nil || root.pipe.rare.inner == nil || root.pipe.rare.inner.lending == nil {
		return
	}
	now := [2]uint64{identities.Load(), drawings.Load()}
	if root.pipe.rare.inner.lending.followed == now {
		return
	}

	l := lendingOf(root)
	l.followed = now
	l.borrowers = slices.DeleteFunc(l.borrowers, func(b *Node) bool {
		drawn := b.drawing()
		if drawn.listedBy != root {
			return true
		}
		if b.top() != root || b.count == 0 {
			drawn.listedBy = nil
			b.unpictured()

			return true
		}
		if drawn.isOutdated(l) {
			// It is told once: what it borrows is asked again when it is drawn, which for
			// one that is hidden may be never.
			drawn.borrowed = nil
			b.unpictured()
			b.pipe.Dirty |= DirtyLayout
			MarkAbove(b)
		}

		return false
	})
}

func (d *drawing) isOutdated(l *lending) bool {
	return slices.ContainsFunc(d.borrowed, func(had borrowed) bool {
		from := l.ids[had.id]

		return from != had.from || versionOf(from) != had.version
	})
}
