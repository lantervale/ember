package ui

import (
	"github.com/lantervale/ember/ease"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/twod"
)

const (
	// overKeyboard is the room, in the window's points, left between a field and the
	// phone's keyboard under it.
	overKeyboard = 12
	// slideTime is how long, in seconds, the page takes to slide: about iOS's keyboard.
	slideTime = 0.25
)

// keyboardSlide is how far up the page is drawn, in the window's points, so that the field
// written in is not under the phone's keyboard. The page is laid out where it was: only the
// drawing moves, and the pointer with it, as a browser's visual viewport does.
type keyboardSlide struct {
	from, to, start float32
	// drawn is how far up the last frame was.
	drawn float32
}

func (s keyboardSlide) at(now float32) float32 {
	gone := min((now-s.start)/slideTime, 1)

	return s.from + (s.to-s.from)*ease.OutCubic(gone)
}

// slid draws the page with draw, slid clear of the keyboard.
func (d *Document) slid(c *twod.Canvas, draw func()) {
	d.aimSlide(c)
	up := d.slide.at(d.clock)
	if up != d.slide.drawn {
		d.slide.drawn = up
		d.replay.repaint = true
		d.why("set repaint by %s", caller())
	}

	t := c.Transform()
	c.SetTransform(t.Mul(geom.Transform2D{X: geom.V2(1, 0), Y: geom.V2(0, 1), Origin: geom.V2(0, -up)}))
	draw()
	c.SetTransform(t)

	if up != d.slide.to {
		d.replay.repaint = true
		d.why("set repaint by %s", caller())
	}
}

// shownAt is r, in the Document's points, where the window shows it: slid with the page.
func (d *Document) shownAt(r geom.Rect) geom.Rect {
	shown := d.toWindow(r)
	shown.Y -= d.slide.drawn

	return shown
}

// aimSlide has the page slide to where the field is clear, from where it is. It holds still
// under a finger, for which a page that moves is a scroll.
func (d *Document) aimSlide(c *twod.Canvas) {
	in := c.Input()
	if in != nil && in.Down(input.MouseLeft) {
		return
	}
	to := d.slideWanted(c)
	if to == d.slide.to {
		return
	}

	from := d.slide.at(d.clock)
	if d.instantScrolls() {
		from = to
	}
	d.slide.from, d.slide.to, d.slide.start = from, to, d.clock
}

// slideWanted is how far up the page has to be for the field written in to show whole over
// the keyboard, or its caret's line when the field is higher than what is left.
func (d *Document) slideWanted(c *twod.Canvas) float32 {
	win := c.Window()
	if win == nil || d.framed != nil {
		return 0
	}
	keyboard := win.SafeArea().Keyboard
	written, writing := d.writtenWithin()
	if keyboard <= 0 || !writing {
		return 0
	}

	left := win.Size().Y - keyboard - overKeyboard
	line, field := d.toWindow(written.line), d.toWindow(written.field)
	shown := field
	if field.H > left-win.SafeArea().Top {
		shown = line
	}

	return min(max(shown.Y+shown.H-left, 0), keyboard)
}

// writing is a text field with the caret, and the caret's line, in the Document's points.
type writing struct {
	field, line geom.Rect
}

// moved is w of a Document at zoom, in the points of the one round it, where at is the
// corner of its iframe's content.
func (w writing) moved(at geom.Vec2, zoom float32) writing {
	place := func(r geom.Rect) geom.Rect {
		return geom.Rect{
			X: at.X + r.X*zoom,
			Y: at.Y + r.Y*zoom,
			W: r.W * zoom,
			H: r.H * zoom,
		}
	}

	return writing{field: place(w.field), line: place(w.line)}
}

// writtenWithin is writtenIn, a field in an iframe that has the focus included.
func (d *Document) writtenWithin() (writing, bool) {
	n := d.focused()
	child := frameOf(n)
	if child == nil || child.framed == nil || child.framed.host != d {
		return d.writtenIn()
	}

	within, writes := child.writtenWithin()
	content, shown := d.contentBox(n)
	if !writes || !shown {
		return writing{}, false
	}

	return within.moved(geom.V2(content.X, content.Y), child.Zoom()), true
}

// writtenIn is where text goes in the last layout, false when no field takes any.
func (d *Document) writtenIn() (writing, bool) {
	n := d.focused()
	t := textOf(d.machine(n))
	if t == nil || t.Editor.ReadOnly || t.Layout == nil || !d.keyed() || d.tree == nil {
		return writing{}, false
	}
	b := d.tree.Of[n]
	if b == nil {
		return writing{}, false
	}

	field := dom.BorderBoxOf(n)
	line := d.lettersCaret(b, t.Layout, t.Caret())
	line.X += field.X - b.Scroll.X
	line.Y += field.Y - b.Scroll.Y

	return writing{field: field, line: line}, true
}
