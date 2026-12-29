package ui

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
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
	at.Y += d.slide.drawn
	hit := paint.HitTest(d.inked(), at.Scale(1/d.Zoom()), paint.Controls(d.machine), paint.Viewport(d.viewport),
		paint.Scale(d.fonts.Scale()))
	for b := hit; b != nil; b = b.Parent {
		if n := dom.Origin(b.Node); n != nil && !n.IsText() {
			return n
		}
	}
	return nil
}
