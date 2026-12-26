package ui

import (
	"math"
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/paint"
)

// dragBelt is how near an edge of a box, in points, a drag that selects text scrolls it.
const dragBelt = 20

// dragFrames is how many times a second Chrome scrolls so, and dragPause the longest time
// between two frames that counts whole.
const (
	dragFrames = 60
	dragPause  = 0.05
)

// dragScroll is what a drag that selects text scrolls, once the pointer moved from where it
// was pressed.
type dragScroll struct {
	from  geom.Vec2
	moved bool
	// last is the clock at the drag's last frame.
	last     float32
	scrolled []*Node
	// scrolling reports a frame that scrolled: the next one goes on, under a still pointer
	// too.
	scrolling bool
}

// startDragScroll arms the scrolling of a drag pressed at.
func (d *Document) startDragScroll(at geom.Vec2) {
	d.textDragged = dragScroll{from: at, last: d.clock}
}

// scrollDrag scrolls the innermost of boxes that can still go the way the pointer at asks:
// up and down, and sideways.
func (d *Document) scrollDrag(boxes []scrollable, at geom.Vec2) {
	drag := &d.textDragged
	elapsed := min(max(d.clock-drag.last, 0), dragPause)
	drag.last = d.clock
	drag.scrolling = false
	if at != drag.from {
		drag.moved = true
	}
	if !drag.moved {
		return
	}

	for _, s := range boxes {
		step := s.towards(at)
		if step == (geom.Vec2{}) {
			continue
		}

		drag.scrolling = true
		d.scrollerOf(s.box.Node).glide = nil
		d.setScroll(s.box, s.bars.Clamp(s.bars.Scroll.Add(step.Scale(elapsed*dragFrames))))
		if !slices.Contains(drag.scrolled, s.box.Node) {
			drag.scrolled = append(drag.scrolled, s.box.Node)
		}

		return
	}
}

// endDragScroll snaps the containers the drag scrolled, as Chrome once the drag ends.
func (d *Document) endDragScroll() {
	for _, n := range d.textDragged.scrolled {
		if b := d.scroller(n); b != nil && d.inDocument(n) {
			d.scrollBoxTo(b, b.Scroll, snapEnd, true, false)
		}
	}
	d.textDragged = dragScroll{}
}

// scrollable is a box a drag may scroll, and the part of it that shows what it scrolls.
type scrollable struct {
	box  *box.Box
	bars paint.Bars
	view geom.Rect
}

// scrollableRound are the containers that scroll b, itself included, innermost first.
func scrollableRound(b *box.Box) []scrollable {
	var out []scrollable
	for _, c := range scrollContainers(b) {
		bars := paint.BarsOf(c, origin(c))
		view := bars.View
		view.W, view.H = bars.Port.X, bars.Port.Y
		out = append(out, scrollable{box: c, bars: bars, view: view})
	}

	return out
}

// scrollableLine is the box of a one-line field, which shows its text in its content box.
func scrollableLine(b *box.Box) scrollable {
	at := origin(b)
	view := b.ContentRect()
	view.X, view.Y = view.X+at.X, view.Y+at.Y

	return scrollable{box: b, bars: paint.BarsOf(b, at), view: view}
}

// towards is how far a frame scrolls s for the pointer at, zero along an axis where s is at
// its end.
func (s scrollable) towards(at geom.Vec2) geom.Vec2 {
	step := geom.V2(
		intoBelt(at.X, s.view.X, s.view.W),
		intoBelt(at.Y, s.view.Y, s.view.H),
	)
	if !canScroll(s.bars, geom.V2(step.X, 0)) {
		step.X = 0
	}
	if !canScroll(s.bars, geom.V2(0, step.Y)) {
		step.Y = 0
	}

	return step
}

// intoBelt is how far a frame scrolls a view from start, size long, for the pointer: by how
// far it lies into the belt along an edge, past the edge counted, and by a point more at the
// end, as Chrome.
func intoBelt(pointer, start, size float32) float32 {
	place := float32(math.Round(float64(pointer)))
	first := start + dragBelt
	last := start + size - dragBelt
	switch {
	case place < first:
		return place - first
	case place > last:
		return place - last + 1
	}

	return 0
}
