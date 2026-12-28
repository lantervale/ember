package ui

import (
	"math"
	"slices"

	"github.com/lantervale/ember/ease"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/paint"
)

const (
	// fingerSlop is how far, in points, a finger goes before it scrolls: less is a tap.
	fingerSlop = 10
	// throwSlowing is how fast a thrown scroll slows down, a second: iOS keeps 0.998 of
	// its speed each millisecond (UIScrollView.DecelerationRate.normal).
	throwSlowing = 2.002
	// throwEnd is the speed, in points a second, a thrown scroll stops at.
	throwEnd = 10
	// throwLook is how long before it lifts, in seconds, a finger's speed is taken over.
	throwLook = 0.1
)

// fingerPress is a finger on the screen, down in what scrolls: a scroll once it goes
// past fingerSlop, else a tap, pressed and released as it lifts.
type fingerPress struct {
	from geom.Vec2
	// at is where it is, and step how far it went since the last frame.
	at, step geom.Vec2
	// scrolls is what the finger scrolls, nil while it may still tap.
	scrolls *Node
	// moved is whether it went past fingerSlop, and stopped whether it came down on what
	// coasted: neither is a tap.
	moved, stopped bool
	// trail is where it was in the last frames, the one that lifts it in place left out: it
	// tells nothing of its speed.
	trail []fingerPlace
}

type fingerPlace struct {
	at   geom.Vec2
	time float32
}

// fingerPointer has a finger scroll the innermost container under it that can go its way,
// and tap where it lifts in its place. It reports whether the finger is its to follow: one
// on a slider, on what is dragged, or on an element that holds the pointer is theirs.
func (d *Document) fingerPointer(in *input.State, at geom.Vec2, hit *box.Box) bool {
	if in.Pressed(input.MouseLeft) && d.fingerCame(in) {
		d.finger = d.fingerDown(at, hit)
	}
	f := d.finger
	if f == nil {
		return false
	}
	if d.capture != nil && !f.moved {
		d.finger = nil
		return false
	}

	down := in.Down(input.MouseLeft)
	f.step = at.Sub(f.at)
	f.at = at
	if down || f.step != (geom.Vec2{}) {
		f.follow(d.clock)
	}
	if !f.moved && at.Sub(f.from).Len() > fingerSlop {
		f.moved = true
		d.pressed = nil
	}
	if f.moved {
		d.scrollByFinger(f)
	}
	if down {
		return true
	}

	d.finger = nil
	if f.moved {
		d.throw(f)
		return true
	}
	if !f.stopped && !inputfeed.Of(in).PressCancelled() {
		d.tap(in, at)
	}

	return true
}

// fingerCame reports whether a finger came down on the screen this frame.
func (d *Document) fingerCame(in *input.State) bool {
	return slices.ContainsFunc(in.Touches(), func(t input.Touch) bool {
		return t.Source == input.Touchscreen && t.Phase == input.TouchBegan
	})
}

// fingerDown is a finger come down on hit, nil where nothing round it scrolls or what it
// pressed takes its moves.
func (d *Document) fingerDown(at geom.Vec2, hit *box.Box) *fingerPress {
	pressed := firstOf(d.hovered)
	_, slides := d.machine(pressed).(*control.Range)
	taken := slides || d.selectOpen() || draggableIn(d.hovered) != nil || frameOf(pressed) != nil
	held := scrollContainers(hit)
	if taken || !slices.ContainsFunc(held, overflows) {
		return nil
	}

	f := &fingerPress{from: at, at: at}
	for _, b := range held {
		s := d.scrollerOf(b.Node)
		if s.glide != nil && s.glide.by == byFinger {
			s.glide = nil
			f.stopped = true
		}
	}
	if !f.stopped {
		d.pressed = d.hovered
	}

	return f
}

// overflows reports whether b holds more than it shows.
func overflows(b *box.Box) bool {
	bars := paint.BarsOf(b, origin(b))

	return bars.Clamp(geom.V2(math.MaxFloat32, math.MaxFloat32)) != bars.Start
}

// follow notes where the finger is, and forgets where it was before throwLook but for the
// last place: after a slow frame, it is all that tells the finger's speed.
func (f *fingerPress) follow(now float32) {
	f.trail = append(f.trail, fingerPlace{at: f.at, time: now})
	for len(f.trail) > 2 && now-f.trail[1].time > throwLook {
		f.trail = f.trail[1:]
	}
}

// speed is how fast the finger went over its trail, in points a second: none for one that
// rested before it lifts at now.
func (f *fingerPress) speed(now float32) geom.Vec2 {
	if len(f.trail) < 2 {
		return geom.Vec2{}
	}
	first, last := f.trail[0], f.trail[len(f.trail)-1]
	if now-last.time > throwLook {
		return geom.Vec2{}
	}

	return last.at.Sub(first.at).Scale(1 / (last.time - first.time))
}

// scrollByFinger moves what f scrolls under it: the innermost container where it came
// down that can go the finger's way, chosen once and kept until it lifts. What of its way
// told it from a tap scrolls nothing.
func (d *Document) scrollByFinger(f *fingerPress) {
	step := f.step
	if f.scrolls == nil {
		way := f.at.Sub(f.from)
		b := scrolledTowards(d.boxAt(f.from), way)
		if b == nil {
			return
		}
		f.scrolls = b.Node
		step = way.Scale(1 - fingerSlop/way.Len())
	}

	b := d.scroller(f.scrolls)
	if b == nil {
		return
	}
	d.wheelTurned(b, step.Scale(-1), true)
}

// scrolledTowards is the innermost container round hit that a finger gone by way can
// scroll, along the way's longer side.
func scrolledTowards(hit *box.Box, way geom.Vec2) *box.Box {
	turn := geom.V2(0, -way.Y)
	if abs32(way.X) > abs32(way.Y) {
		turn = geom.V2(-way.X, 0)
	}

	for _, b := range scrollContainers(hit) {
		if canScroll(paint.BarsOf(b, origin(b)), turn) {
			return b
		}
		if overscrollContained(b, turn) {
			return nil
		}
	}

	return nil
}

// throw has what f scrolled go on at the finger's speed, slowing down as iOS slows it, to
// where it snaps, or to its end.
func (d *Document) throw(f *fingerPress) {
	if f.scrolls == nil || d.scroller(f.scrolls) == nil {
		return
	}

	b := d.scroller(f.scrolls)
	s := d.scrollerOf(f.scrolls)
	s.wheeling = false
	speed := f.speed(d.clock).Scale(-1)
	bars := paint.BarsOf(b, origin(b))
	if d.instantScrolls() || abs32(longest(speed)) <= throwEnd {
		d.glideTo(b, s, b.Scroll, bars.Clamp(d.snap(b, b.Scroll, b.Scroll, snapEnd)), true)
		return
	}

	aim := b.Scroll.Add(speed.Scale(1 / throwSlowing))
	to := bars.Clamp(d.snap(b, b.Scroll, bars.Clamp(aim), snapEnd))
	if to == b.Scroll {
		return
	}

	s.glide = thrown(b.Scroll, to, longest(speed), d.clock)
	d.unsettled = true
}

// thrown is the glide from from to to of a scroll thrown at speed at now. One that its end
// stops short keeps its speed to there.
func thrown(from, to geom.Vec2, speed, now float32) *glide {
	seconds := float32(math.Log(float64(abs32(speed)/throwEnd))) / throwSlowing

	covered := throwSlowing * longest(to.Sub(from)) / speed
	if covered > 0 && covered < 1 {
		stopped := float32(-math.Log(float64(1-covered))) / throwSlowing
		seconds = min(seconds, stopped)
	}

	return &glide{
		from:  from,
		to:    to,
		start: now,
		dur:   seconds,
		by:    byFinger,
		curve: slowing(seconds),
	}
}

// slowing is the curve of a scroll that loses its speed at throwSlowing over seconds.
func slowing(seconds float32) ease.Func {
	gone := func(share float32) float32 {
		return float32(1 - math.Exp(float64(-throwSlowing*seconds*share)))
	}
	whole := gone(1)

	return func(t float32) float32 { return gone(t) / whole }
}

// tap presses and releases what is at at, as a mouse's button would in two frames.
func (d *Document) tap(in *input.State, at geom.Vec2) {
	d.leftPress(in, at, nil, paint.Pick{Index: -1})

	opened := d.pressOpened
	list, _ := d.machine(opened).(*control.Select)
	d.leftRelease(in, list, paint.Pick{Select: opened, Index: -1, Self: true})
}
