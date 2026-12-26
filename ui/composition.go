package ui

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/textedit"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/control"
)

// compose shows in the focused text field n, whose text is t, what in's input method has
// not finished, and reports whether there is any. Given up, it takes the selection it
// stood for with it, as Chrome.
func (d *Document) compose(in *input.State, n *Node, t *control.Text) bool {
	composed := t.Composes()
	c := in.Composition()
	if t.Compose(c.Text, c.From, c.To) {
		d.replay.repaint = true
	}
	composes := t.Composes()

	if from, to := t.Editor.Selection(); composed && !composes && from != to {
		d.fire(n, t.Key(textedit.Backspace, false, nil))
	}

	return composes
}

// keepComposed ends the composition of n's field t by typing what it shows, as Chrome does
// when the focus or a press goes elsewhere.
func (d *Document) keepComposed(n *Node, t *control.Text) {
	if !t.Composes() {
		return
	}
	text := t.TakeComposed()
	d.endedComposing = true

	if number, ok := d.machine(n).(*control.Number); ok {
		d.fire(n, number.Type(text))
		return
	}
	d.fire(n, t.Type(text))
}

// dropComposed ends the composition of a field whose text is about to be another.
func (d *Document) dropComposed(t *control.Text) {
	if !t.Composes() {
		return
	}
	t.TakeComposed()
	d.endedComposing = true
}

// tellDropped has the window's input method forget a composition the Document ended.
func (d *Document) tellDropped(in *input.State) {
	if !d.endedComposing {
		return
	}
	d.endedComposing = false
	inputfeed.Of(in).DropComposition()
}

// tellCaret says where the focused text field's caret is in the window, for an input
// method to put its list of candidates there.
func (d *Document) tellCaret(c *twod.Canvas) {
	in := c.Input()
	n := d.focused()
	t := textOf(d.machine(n))
	if in == nil || t == nil || t.Editor.ReadOnly || t.Layout == nil || !d.keyed() {
		return
	}
	b := d.tree.Of[n]
	if b == nil {
		return
	}
	caret, ok := caretBox(b, t.Layout, t.Caret())
	if !ok {
		return
	}

	corner := geom.V2(n.Box().X, n.Box().Y).Sub(b.Scroll)
	top := d.inWindow(c, corner.Add(geom.V2(caret.X, caret.Y)))
	bottom := d.inWindow(c, corner.Add(geom.V2(caret.X+caret.W, caret.Y+caret.H)))
	inputfeed.Of(in).SetTextCaret(geom.Rect{
		X: top.X,
		Y: top.Y,
		W: bottom.X - top.X,
		H: bottom.Y - top.Y,
	})
}

// inWindow is at, a point of the Document c draws, in the window's points: c.Local undone.
func (d *Document) inWindow(c *twod.Canvas, at geom.Vec2) geom.Vec2 {
	origin := c.Local(geom.Vec2{})
	local := geom.Transform2D{
		X:      c.Local(geom.V2(1, 0)).Sub(origin),
		Y:      c.Local(geom.V2(0, 1)).Sub(origin),
		Origin: origin,
	}

	return local.Inverse().Xform(at.Scale(d.Zoom()))
}
