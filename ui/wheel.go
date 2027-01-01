package ui

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/paint"
)

// WheelScroll has the wheel, a trackpad's two fingers too, scroll the
// Document f times what it says: 2 twice as far, 0.5 half, a negative f
// the other way, 0 not at all. 1, the default, is the wheel as it comes.
// It is what the person at the window asked of their wheel, so the
// factor of the Document in the window holds for those it shows in its
// iframes, whatever their own. Only scrolling is scaled: the window's
// input, and a number field the wheel steps, read the wheel as it is
// (decision 0110).
func WheelScroll(f float32) DocumentOption { return func(d *Document) { d.SetWheelScroll(f) } }

// WheelScroll is how many times what the wheel says the Document scrolls
// by, 1 unless set: its own, also while a Document around it has another.
func (d *Document) WheelScroll() float32 { return d.wheel }

// SetWheelScroll changes the factor from the next turn of the wheel.
func (d *Document) SetWheelScroll(f float32) { d.wheel = f }

// wheeled is the wheel's turn w as the Document scrolls by it: by the
// factor of the Document in the window.
func (d *Document) wheeled(w geom.Vec2) geom.Vec2 {
	root := d
	for root.framed != nil {
		root = root.framed.host
	}
	return w.Scale(root.wheel)
}

// turned is how far in's wheel has the Document scroll this frame, sideways with Shift.
func (d *Document) turned(in *input.State) geom.Vec2 {
	w := in.Wheel()
	if inputfeed.Of(in).RawDown(int(input.KeyShift)) && w.X == 0 {
		w = geom.V2(w.Y, 0)
	}

	return d.wheeled(w)
}

// turn scrolls by w the innermost of held that can still go that way, and reports whether
// one did, or keeps the wheel from those around it.
func (d *Document) turn(held []*box.Box, w geom.Vec2, precise bool) bool {
	for _, b := range held {
		if !canScroll(paint.BarsOf(b, origin(b)), w) {
			if overscrollContained(b, w) {
				return true
			}
			continue
		}
		step := d.lineStep(b) * 3
		if precise {
			step = pointsPerPreciseLine
		}
		d.wheelTurned(b, w.Scale(step), precise)
		return true
	}

	return false
}

// turnBehind scrolls what is where the wheel turns in a window the pointer is out of, as
// macOS turns it over a window behind the active one: the element there is not hovered, and
// hears nothing (decision 0312).
func (d *Document) turnBehind(c *twod.Canvas, in *input.State) {
	w := d.turned(in)
	if w == (geom.Vec2{}) || d.framed != nil || !inputfeed.Of(in).PointerGone() {
		return
	}
	if o := &d.owner; o.w != nil && !wm.TakesPointer(o.w, o.win, o.e) {
		return
	}

	at := c.Local(in.Mouse())
	n := hitNode(d.boxAt(at.Scale(1 / d.Zoom())))
	if n != nil && n != d.top() && n != d.pageBody() {
		inputfeed.Of(in).CapturePointer()
		d.cover(c)
	}
	d.turnAt(at, w, in.WheelPrecise())
}

// turnAt scrolls by w what is at at, in the space BoxOf answers in: in the iframe there
// first, then round it. It reports whether the wheel was taken.
func (d *Document) turnAt(at, w geom.Vec2, precise bool) bool {
	hit := d.boxAt(at.Scale(1 / d.Zoom()))
	n := hitNode(hit)
	if inner, ok := d.FramePoint(n, at); ok && frameOf(n).turnAt(inner, w, precise) {
		return true
	}

	return d.turn(scrollContainers(hit), w, precise)
}
