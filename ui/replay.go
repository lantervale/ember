package ui

import (
	"math"
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/lantervale/ember/ui/paint"
)

// replay is what a Document keeps to draw a frame again when nothing in
// it changed: the last frame's drawing, and what tells a changed frame.
type replay struct {
	// in is the input the last frame read: the window's, or an idle one
	// while another owns it.
	in       *input.State
	last     *twod.Recording
	recorded bool
	// repaint is set by anything that changed what paint would draw:
	// a change css saw, a layout that moved boxes, a scroll.
	repaint bool
	// changed is set by a restyle or a layout alone: a frame whose changes
	// all lie in chunks of the tree draws those again and replays the rest
	// (decision 0286); rebuilt is whether this frame did so.
	changed, rebuilt bool
	// moving are the elements whose shown values moved in the last frame:
	// the chunks holding them are drawn again once the move ends. spared is
	// the list before it, whose room the next one takes.
	moving, spared []*dom.Node
	// invalidated is set by Invalidate until the next frame: a canvas drawn
	// in its place, covered, then repaints the frame.
	invalidated bool
	// live is what the last paint drew apart from the rest, the chunks a
	// replay draws again in their gaps (decision 0286); animating is
	// whether a transition ran in the last frame, and glided whether a
	// scroll glided in this one.
	live              paint.LiveSet
	animating, glided bool
	// dragged is whether a drag that selects scrolled in this frame: the
	// next one goes on, under a still pointer too.
	dragged bool
	// opts are the paint options a frame of live parts takes, made once
	// for viewport and scale, so such a frame allocates nothing.
	opts []paint.Option
	// frame is what each paint takes from this frame, through frameOpts:
	// opts and Each(&frame).
	frame      paint.Frame
	frameOpts  []paint.Option
	placedOpts []paint.Option
	optsAt     geom.Rect
	optsScale  float32
	size       geom.Vec2
	scale      float32
	// replayedLast is whether the last frame replayed, and quiet whether
	// this one, so far, changed nothing: interact then reuses its last
	// hit tests.
	replayedLast, quiet bool
	// slid is set by a scroll until the next hit test: something else may lie under a pointer
	// that stays.
	slid bool
	// movedUnder is whether something that moves may have been under the pointer in the last
	// frame (movesUnder).
	movedUnder bool
	// hit and pick are the last hit tests' answers.
	hit   *box.Box
	hitOn *Node
	pick  paint.Pick
	// restyled is how many elements css had styled when the tree's ink
	// was last known to stand (inked).
	restyled int
	// fill draws a live part in its gap of a replay on the canvas on.
	fill func(gap int)
	on   *twod.Canvas
	// scrolled is set when the viewport alone scrolled since the last frame:
	// the chunk, when built, is placed again, nothing repainted.
	scrolled bool
	chunk    scrollChunk
	// refused is the last chunk thrown away as it was built, for what a scroll may not move.
	refused scrollChunk
	pace    scrollPace
}

// scrollPace is whether drawing a page in an iframe a screen ahead pays: a drawing ahead costs more
// than one of what shows, and a page that changes as it scrolls throws it away.
type scrollPace struct {
	// placed is how many frames a scroll placed the last drawing in.
	placed int
	// rests is set once scrolls alone asked for the page rest times in a row, alone so far, and until
	// a drawing ahead is placed in fewer frames than worthAhead. rest is leastRest where it is 0.
	rests       bool
	alone, rest int
}

// A drawing ahead costs two drawings or so, which two frames placed make up for. leastRest scrolls in
// a row that nothing else came with say that the page is at rest, and twice as many after each
// drawing that did not pay, up to mostRest: a long article whose pictures come as it scrolls had five
// such frames in a row at most, and a page at rest loses the gain of its first ones alone.
const (
	worthAhead = 2
	leastRest  = 8
	mostRest   = 32
)

// paysAhead notes that the page is painted for why, its last drawing ahead thrown away if built, and
// reports whether to draw it ahead.
func (p *scrollPace) paysAhead(built bool, why string) bool {
	rest := max(p.rest, leastRest)
	switch {
	case built && p.placed < worthAhead:
		p.rests, p.alone = false, 0
		rest = min(2*rest, mostRest)
	case built:
		rest = leastRest
	}
	p.placed, p.rest = 0, rest

	if why == repaintScrolled {
		p.alone++
	} else {
		p.alone = 0
	}
	p.rests = p.rests || p.alone >= rest

	return p.rests
}

// scrollChunk is what the last whole paint of a Document whose viewport scrolls
// built (decision 0286): the page drawn a screen ahead of the viewport on
// each side, kept to be placed by the scroll since. at is the viewport's
// scroll it was painted at, on device pixels, ahead how far past the
// viewport it drew, and built whether there is one.
type scrollChunk struct {
	at, ahead geom.Vec2
	built     bool
}

// Why a frame repaints, as the F3 overlay counts them.
const (
	replayed          = "ui replays"
	replayedAround    = "ui replays round live"
	replayedScrolled  = "ui replays: scrolled"
	replayedRebuilt   = "ui replays: rebuilt"
	repaintFirst      = "ui repaints: first"
	repaintChanged    = "ui repaints: changed"
	repaintTransition = "ui repaints: transition"
	repaintLive       = "ui repaints: live"
	repaintInput      = "ui repaints: input"
	repaintSize       = "ui repaints: size"
	repaintRefused    = "ui repaints: state"
	repaintKeptOff    = "ui repaints: kept off"
	repaintScrolled   = "ui repaints: scrolled"
)

// repaintReason is why this frame must be painted, "" when only the clock
// moved: nothing css or layout saw changed, no transition started or
// stopped, those running moved only what the last paint drew apart, no
// input arrived but a pointer move, and the canvas is the same size and
// scale. The last frame is then replayed, its live parts drawn again on
// top or in their gaps. A pointer move alone repaints nothing: where it
// changed a hover, a cursor or a scroll, that change marked the Document
// changed.
func (d *Document) repaintReason(c *twod.Canvas, size geom.Vec2, animating bool) string {
	switch {
	case kept.Now() == kept.Off:
		return repaintKeptOff
	case !d.replay.recorded:
		return repaintFirst
	case d.replay.repaint || d.replay.changed:
		return repaintChanged
	case animating != d.replay.animating, animating && !d.movesApart():
		return repaintTransition
	case inputArrived(c):
		return repaintInput
	case size != d.replay.size || d.fonts.Scale() != d.replay.scale:
		return repaintSize
	}
	return ""
}

// inputArrived reports whether input the paint may show arrived this
// frame: anything but a pointer move or a turn of the wheel alone, whose
// scroll asks for what it needs (refresh); a drag is among them, which
// moves what it holds (a slider's thumb, a field's selection).
func inputArrived(c *twod.Canvas) bool {
	in := c.Input()
	if in == nil {
		return false
	}
	feed := inputfeed.Of(in)
	if !feed.Changed() {
		return false
	}

	return !feed.OnlyPointed() || dragging(in)
}

// dragging reports a mouse button held.
func dragging(in *input.State) bool {
	return in.Down(input.MouseLeft) || in.Down(input.MouseRight) || in.Down(input.MouseMiddle)
}

// movesApart reports whether what moved this frame, or in the last one and
// stopped, is only what elements show, each in a stacking context the last paint drew in a gap of its
// own, which a replay round them draws again.
func (d *Document) movesApart() bool {
	for n := range d.moving() {
		if !d.replay.live.Apart(n) {
			return false
		}
	}
	for _, n := range d.replay.moving {
		if !d.replay.live.Apart(n) {
			return false
		}
	}

	return true
}

// quietNow is whether nothing changed this frame before interact: no input, nothing css or
// layout saw, nothing scrolled since the last hit test, and the last frame
// replayed, so what lies under the pointer is what lay there. Transitions
// and animations may run, away from the pointer.
func (d *Document) quietNow(c *twod.Canvas) bool {
	in := c.Input()
	switched := in != d.replay.in
	d.replay.in = in

	slid := d.replay.slid
	d.replay.slid = false

	was := d.replay.movedUnder
	d.replay.movedUnder = d.movesUnder(d.mouse(c))
	if slid || was || d.replay.movedUnder {
		return false
	}

	return !switched && d.replay.replayedLast && !d.replay.repaint && !d.replay.changed &&
		(in == nil || !inputfeed.Of(in).Changed())
}

// inked is d's tree for a paint or a hit test, its boxes' ink to work out
// again (box.Tree.Inked) when css styled an element since it last was:
// shadows, outlines and transforms change it and ask for no layout. A
// transition moving them does too (reink). It is marked with no top layer
// while no modal dialog nor popover is open, nor one leaving the top
// layer, so paint walks it for none.
func (d *Document) inked() *box.Tree {
	if n := d.trans.Restyled(); n != d.replay.restyled {
		d.replay.restyled = n
		if d.tree != nil {
			d.tree.DropInk()
		}
	}
	if d.tree != nil {
		d.tree.NoTopLayer = len(d.modals) == 0 && len(d.openPopovers) == 0 && !d.stillLeavingTop()
	}
	return d.tree
}

// reink has the ink of what transitions and animations move in this frame,
// or moved in the last one, worked out again where the tree stands.
func (d *Document) reink() {
	if d.tree == nil {
		return
	}

	var moved []*box.Box
	add := func(n *Node) {
		if b := d.tree.Of[n]; b != nil {
			moved = append(moved, b)
		}
	}
	for _, n := range d.replay.moving {
		add(n)
	}
	for n := range d.moving() {
		add(n)
	}
	paint.Reink(d.tree, moved)
}

// options are the paint options of d's frames but the clock's, kept for
// the viewport and scale they were made for.
func (d *Document) options() []paint.Option {
	if d.replay.opts == nil || d.replay.optsAt != d.viewport || d.replay.optsScale != d.fonts.Scale() {
		d.replay.opts = []paint.Option{
			paint.Faces(d.face),
			paint.Fonts(d.fonts),
			paint.Controls(d.machine),
			paint.Viewport(d.viewport),
			paint.Images(d.paintImage),
			paint.Orientations(d.ImageOrientation),
			paint.Shown(d.pictureShown),
			paint.Vectors(d.vector),
			paint.Filters(d.svgFilter),
			paint.Scale(d.fonts.Scale()),
			paint.Timed(d.paintRun),
		}
		d.replay.frameOpts = slices.Concat(d.replay.opts, []paint.Option{paint.Each(&d.replay.frame)})
		d.replay.optsAt, d.replay.optsScale = d.viewport, d.fonts.Scale()
	}
	return d.replay.opts
}

// frameOptions are options() and this frame's paint.Frame.
func (d *Document) frameOptions() []paint.Option {
	d.options()
	return d.replay.frameOpts
}

// count adds one to the World's counter name, for the F3 overlay.
func count(c *twod.Canvas, name string) {
	if w := c.World(); w != nil {
		w.Stats().Count(name)
	}
}

// replayAroundAt replays the last frame, placed by p, round the live parts
// it drew in their place, covered, each drawn again in its gap (decision
// 0166), reporting whether it did: not when the frame was kept whole.
func (d *Document) replayAroundAt(c *twod.Canvas, p twod.Placing) bool {
	if d.replay.fill == nil {
		d.replay.fill = func(i int) {
			on := d.replay.on
			t, z := on.Transform(), d.Zoom()
			if z != 1 {
				on.SetTransform(t.Mul(geom.Transform2D{X: geom.V2(z, 0), Y: geom.V2(0, z)}))
			}
			paint.FillGap(on, &d.replay.live, i, d.clock, d.replay.placedOpts...)
			on.SetTransform(t)
		}
	}
	d.replay.on = c
	d.placedOptions(c)
	ok := c.ReplayAroundAt(d.replay.last, p, d.replay.fill)
	d.replay.on = nil
	return ok
}

// dropDrawing lets go of what d last drew, and of what the GPU holds of it: its next frame paints.
func (d *Document) dropDrawing() {
	d.replay.last, d.replay.recorded = nil, false
	d.replay.live = paint.LiveSet{}
	d.replay.chunk, d.replay.refused, d.replay.pace = scrollChunk{}, scrollChunk{}, scrollPace{}
	d.replay.repaint = true
}

// stillLeavingTop reports whether a popover hidden is still in the top
// layer, held there by its overlay transition, forgetting those that
// left it or the Document.
func (d *Document) stillLeavingTop() bool {
	for n := range d.leavingTop {
		st := dom.Data(n).Style
		held := st != nil && st.InTopLayer()
		if !held || !d.holdsNode(n) {
			delete(d.leavingTop, n)
		}
	}
	return len(d.leavingTop) > 0
}

// holdsNode reports whether n is in the Document's tree.
func (d *Document) holdsNode(n *Node) bool {
	return d.inDocument(n)
}

// placedTolerance is how far, in device pixels, a vertex of a placed frame
// may lie from a whole paint's under the check: a translation added to a
// float position rounds as the whole paint's arithmetic does not, within
// a 256th of a pixel, below what any pixel shows (decision 0286).
const placedTolerance = 1.0 / 256

// glyphStep is how far apart the places are that text is drawn at, in device
// pixels: as far as a chunk placed between two pixels may have it from where a
// whole paint would.
const glyphStep = 0.5

// checkKept holds the frame replayed since m to a whole paint of the
// same, under EMBER_UI_KEPT=check (decision 0286), its chunks drawn in
// their place.
func (d *Document) checkKept(c *twod.Canvas, m twod.Mark) {
	if kept.Now() != kept.Check || kept.Holding() {
		return
	}
	var scratch paint.LiveSet
	frame := d.replay.frame
	frame.Time, frame.Live = d.clock, &scratch
	tolerance := float32(placedTolerance)
	if kept.TookBetween() {
		tolerance += glyphStep
	}
	opts := append(slices.Clone(d.options()), paint.Each(&frame))
	var what string
	var same bool
	whole := func() { d.zoomed(c, func() { paint.Paint(c, d.inked(), opts...) }) }
	kept.Hold(func() {
		// the frame may be a screen ahead, placed: held inside the viewport
		what, same = c.SameDrawingInside(m, tolerance, d.placing(c, geom.Vec2{}).Clip, whole)
	})
	if !same {
		kept.Differ(what)
	}
}

// drawHeld draws d as a whole paint of the Document round it would, while
// a check paints that one: what d last drew, replayed round its chunks.
// False when d has no frame to replay here, to be drawn as any frame.
func (d *Document) drawHeld(c *twod.Canvas) bool {
	if !d.replay.recorded {
		return false
	}
	p, placed := d.placement(c)

	return placed && d.replayAroundAt(c, p)
}

// chunked reports whether d's whole paints build a chunk: d is drawn under
// no clip, which would move with a chunk placed by the scroll, its viewport
// scrolls, frames are kept, and the last paint drew no background fixed to
// the viewport, which would move too. Nor is one built again near where one
// was refused: what was in its way may lie past the window, where only a
// paint ahead sees it. A Document in an iframe builds none until its first
// scroll: many are never scrolled, and a chunk is drawn a screen ahead.
func (d *Document) chunked() bool {
	if d.framed != nil && !d.framed.scrolled {
		return false
	}
	scrolls := d.unclipped() && d.tree != nil && d.tree.Root.Kind == box.Viewport

	return scrolls && kept.Now() != kept.Off && !d.replay.frame.Fixed && !d.refusedNear()
}

// refusedNear reports whether the last chunk refused was built less than half a screen from
// where the viewport is scrolled.
func (d *Document) refusedNear() bool {
	k := &d.replay.refused
	if !k.built {
		return false
	}
	gone := d.snappedScroll().Sub(k.at)

	return math.Abs(float64(gone.X)) < float64(k.ahead.X/2) && math.Abs(float64(gone.Y)) < float64(k.ahead.Y/2)
}

// unclipped reports whether d is drawn under no clip: in its window, or in an iframe that
// cuts it after (paint's frameCut).
func (d *Document) unclipped() bool { return !dom.Data(d.top()).Clipped() }

// snappedScroll is the viewport's scroll as paint applies it, on device
// pixels.
func (d *Document) snappedScroll() geom.Vec2 { return paint.ScrollOf(d.tree.Root, d.fonts.Scale()) }

// placing is where the chunk is drawn this frame: moved by delta, the
// viewport's scroll since it was built, and cut to the viewport, in the
// window's points.
func (d *Document) placing(c *twod.Canvas, delta geom.Vec2) twod.Placing {
	z := d.Zoom()
	xf := c.Transform().Mul(geom.Transform2D{X: geom.V2(z, 0), Y: geom.V2(0, z)})

	return twod.Placing{Offset: xf.BasisXform(delta), Clip: boundsUnder(xf, d.viewport), Clipped: true}
}

// placement is where the last frame is replayed this frame: as it was
// when no chunk is built, else placed by the viewport's scroll since the
// chunk was. False when the chunk does not reach what the scroll brings
// into view, or the viewport scrolled with no chunk to place: the frame
// repaints.
func (d *Document) placement(c *twod.Canvas) (twod.Placing, bool) {
	k := &d.replay.chunk
	if !k.built {
		return twod.Placing{}, !d.replay.scrolled
	}
	delta := k.at.Sub(d.snappedScroll())
	if math.Abs(float64(delta.X)) > float64(k.ahead.X) || math.Abs(float64(delta.Y)) > float64(k.ahead.Y) {
		return twod.Placing{}, false
	}

	return d.placing(c, delta), true
}

// cutBuilt cuts the frame paintWhole just painted a screen ahead to the
// viewport: the recording keeps the whole chunk, the frame shows its
// viewport. A frame that could not be kept builds no chunk, nor does one
// holding a background fixed to the viewport: placed, it would move.
func (d *Document) cutBuilt(c *twod.Canvas, m twod.Mark) {
	c.CutSince(m, d.placing(c, geom.Vec2{}).Clip)
	d.replay.refused = scrollChunk{}
	if !d.replay.recorded || d.replay.frame.Fixed {
		d.replay.refused = d.replay.chunk
		d.replay.chunk = scrollChunk{}
	}
}

// placedOptions are options() and the placing of the chunks kept by
// reference, each drawn again in its gap by reference, moved by its box's
// move since the paint; cut to the viewport on c when the frame was
// painted a screen ahead of it (decision 0286).
func (d *Document) placedOptions(c *twod.Canvas) {
	opts := d.options()
	placed := paint.Placed()
	if d.replay.chunk.built {
		placed = paint.PlacedIn(d.placing(c, geom.Vec2{}).Clip)
	}

	d.replay.placedOpts = append(d.replay.placedOpts[:0], opts...)
	d.replay.placedOpts = append(d.replay.placedOpts, placed)
}
