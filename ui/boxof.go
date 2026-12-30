package ui

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/paint"
)

// BoxOf is n's content box in its window's points (the Document's, times its zoom), for a
// Document drawn in a window, where a game places what it draws itself
// over an element that only reserves room; false while n isn't laid out,
// isn't shown or isn't in the Document. A page slid up, clear of a phone's keyboard, has it
// where it shows. It is the last layout's: a resize reaches it the frame
// after. BoxesOf has the border box too, the one Width sets under kit.Base.
func (d *Document) BoxOf(n *Node) (geom.Rect, bool) {
	content, ok := d.contentBox(n)
	if !ok {
		return geom.Rect{}, false
	}

	return d.shownAt(content), true
}

// BorderBox is n's border box after the last layout, in the Document's points, before the
// window's zoom: what a browser's getBoundingClientRect gives. It is empty for a node that is
// not laid out, is not shown, or is not in the Document. BoxOf gives the content box, in the
// window's points.
func (d *Document) BorderBox(n *Node) geom.Rect {
	if n == nil || !d.holds(n) {
		return geom.Rect{}
	}

	return dom.BorderBoxOf(n)
}

// contentBox is n's content box in the Document's points, false as BoxOf is.
func (d *Document) contentBox(n *Node) (geom.Rect, bool) {
	if d.tree == nil || n == nil {
		return geom.Rect{}, false
	}
	b := d.tree.Of[n]
	if b == nil {
		return geom.Rect{}, false
	}
	if undisplayed(n) || !d.holds(n) {
		return geom.Rect{}, false
	}
	r := dom.BorderBoxOf(n)
	l, t := b.Border.Left+b.Padding.Left, b.Border.Top+b.Padding.Top
	w := r.W - l - b.Border.Right - b.Padding.Right
	h := r.H - t - b.Border.Bottom - b.Padding.Bottom

	return geom.Rect{X: r.X + l, Y: r.Y + t, W: max(w, 0), H: max(h, 0)}, true
}

// undisplayed reports a node that is display: none or in an element that is.
func undisplayed(n *Node) bool {
	for p := n; p != nil; p = dom.ParentOf(p) {
		if st := dom.Data(p).Style; st != nil && st.Display == computed.DisplayNone {
			return true
		}
	}

	return false
}

// ElementAt is the innermost element under at, a point in the space BoxOf
// answers in, as the DOM's elementFromPoint: what a click there would
// find, through what takes no pointer; nil where no box takes it, outside
// the Document and before its first layout.
func (d *Document) ElementAt(at geom.Vec2) *Node {
	if d.tree == nil {
		return nil
	}

	in, opts := d.inTree(at), d.hitOptions()
	hit := paint.HitTest(d.inked(), in, opts...)

	return d.shapeAt(hit, elementOf(hit), in, opts...)
}

// ElementsAt are the elements under at, as the DOM's elementsFromPoint: the one ElementAt
// answers, then each that a click there would find with those before it out of the way. One that
// holds another is there only where it has a box under at itself, and one whose ::before or
// ::after lies under another element is there again.
func (d *Document) ElementsAt(at geom.Vec2) []*Node {
	if d.tree == nil {
		return nil
	}

	var elements []*Node
	if shape := d.ElementAt(at); shape != nil && d.tree.Of[shape] == nil {
		elements = append(elements, shape)
	}
	for _, b := range paint.HitAll(d.inked(), d.inTree(at), d.hitOptions()...) {
		n := elementOf(b)
		again := len(elements) > 0 && elements[len(elements)-1] == n
		if n != nil && !again {
			elements = append(elements, n)
		}
	}

	return elements
}

// PositionAt is the place in a text nearest at, a point in the space BoxOf answers in, as the
// DOM's caretPositionFromPoint: in the text that the element under at holds, whether it may be
// selected or not. In a text field Node is the field, and Offset counts in its value. It is
// false where the element holds no text. Where no element is, it is the nearest in the Document.
func (d *Document) PositionAt(at geom.Vec2) (Position, bool) {
	in := d.inTree(at)
	n := d.ElementAt(at)
	if n == nil {
		return d.nearest(in, nil, true)
	}

	if t := textOf(d.machine(n)); t != nil {
		d.layText()
		offset, ok := d.positionAt(n, t, in)

		return Position{Node: n, Offset: offset}, ok
	}
	b := d.tree.Of[n]
	if b == nil {
		return Position{}, false
	}

	return d.nearest(in, b, true)
}

// inTree is at, a point in the space BoxOf answers in, in that of the tree of boxes.
func (d *Document) inTree(at geom.Vec2) geom.Vec2 {
	at.Y += d.slide.drawn

	return at.Scale(1 / d.Zoom())
}

func (d *Document) hitOptions() []paint.Option {
	return []paint.Option{
		paint.Controls(d.machine),
		paint.Viewport(d.viewport),
		paint.Scale(d.fonts.Scale()),
	}
}

// elementOf is the element b is of, or the innermost round it; nil for none.
func elementOf(b *box.Box) *Node {
	for ; b != nil; b = b.Parent {
		if n := dom.Origin(b.Node); n != nil && !n.IsText() {
			return n
		}
	}

	return nil
}
