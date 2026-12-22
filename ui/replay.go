package ui

import (
	"math"
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/lantervale/ember/ui/paint"
)

// replay is what a Document keeps to draw a frame again when nothing in
// it changed: the last frame's drawing, and what tells a changed frame.
type replay struct {
	// in is the input the last frame read: the window's, or an idle one
	// while another owns it.
	in       *input.State
	last     twod.Recording
	recorded bool
	// repaint is set by anything that changed what paint would draw:
	// a change css saw, a layout that moved boxes, a scroll.
	repaint bool
	// invalidated is set by Invalidate until the next frame: a canvas drawn
	// in its place, covered, then repaints the frame.
	invalidated bool
	// live is what the last paint drew live (decision 0052), and inPlace
	// whether it was drawn in its place, something painted after a part
	// covering it; animating is whether a transition ran in the last frame,
	// and glided whether a scroll glided in this one.
	live                       paint.LiveSet
	inPlace, animating, glided bool
	// opts are the paint options a frame of live parts takes, made once
	// for viewport and scale, so such a frame allocates nothing.
	opts []paint.Option
	// frame is what each paint takes from this frame, through frameOpts:
	// opts and Each(&frame).
	frame     paint.Frame
	frameOpts []paint.Option
	optsAt    geom.Rect
	optsScale float32
	size      geom.Vec2
	scale     float32
	// replayedLast is whether the last frame replayed, and quiet whether
	// this one, so far, changed nothing: interact then reuses its last
	// hit tests.
	replayedLast, quiet bool
	// hit and pick are the last hit tests' answers.
	hit  *box.Box
	pick paint.Pick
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
	replayedLive      = "ui replays + live"
	replayedAround    = "ui replays round live"
	replayedScrolled  = "ui replays: scrolled"
	repaintFirst      = "ui repaints: first"
	repaintChanged    = "ui repaints: changed"
	repaintTransition = "ui repaints: transition"
	repaintLive       = "ui repaints: live"
	repaintInput      = "ui repaints: input"
	repaintSize       = "ui repaints: size"
	repaintCanvas     = "ui repaints: canvas"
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
	case d.replay.repaint:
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
// frame: anything but a pointer move alone, a drag among them, which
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

	return !feed.OnlyPointerMoved() || dragging(in)
}

// dragging reports a mouse button held.
func dragging(in *input.State) bool {
	return in.Down(input.MouseLeft) || in.Down(input.MouseRight) || in.Down(input.MouseMiddle)
}

// movesApart reports whether what moved this frame is only what elements
// show, each in a stacking context the last paint drew in a gap of its
// own, which a replay round them draws again: no scroll glided.
func (d *Document) movesApart() bool {
	if d.replay.glided {
		return false
	}
	for n := range d.trans.Moving() {
		if !d.replay.live.Apart(n) {
			return false
		}
	}
	return true
}

// quietNow is whether nothing changed this frame before interact: no
// input, nothing css or layout saw, no transition, and the last frame
// replayed, so what lies under the pointer is what lay there.
func (d *Document) quietNow(c *twod.Canvas, animating bool) bool {
	in := c.Input()
	switched := in != d.replay.in
	d.replay.in = in
	return !switched && d.replay.replayedLast && !d.replay.repaint && !animating &&
		(in == nil || !inputfeed.Of(in).Changed())
}

// inked is d's tree for a paint or a hit test, its boxes' ink to work out
// again (box.Tree.Inked) when css styled an element since it last was:
// shadows, outlines and transforms change it and ask for no layout. A
// transition moving them does too (Draw). It is marked with no top layer
// while no modal dialog nor popover is open, nor one leaving the top
// layer, so paint walks it for none.
func (d *Document) inked() *box.Tree {
	if n := d.trans.Restyled(); n != d.replay.restyled {
		d.replay.restyled = n
		if d.tree != nil {
			d.tree.Inked = false
		}
	}
	if d.tree != nil {
		d.tree.NoTopLayer = len(d.modals) == 0 && len(d.openPopovers) == 0 && !d.stillLeavingTop()
	}
	return d.tree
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

// replayAround replays the last frame round the live parts it drew in
// their place, covered, each drawn again in its gap (decision 0166),
// reporting whether it did: not when the frame was kept whole.
func (d *Document) replayAround(c *twod.Canvas) bool { return d.replayAroundAt(c, twod.Placing{}) }

// replayAroundAt is replayAround with the parts placed by p.
func (d *Document) replayAroundAt(c *twod.Canvas, p twod.Placing) bool {
	if d.replay.fill == nil {
		d.replay.fill = func(i int) {
			on := d.replay.on
			t, z := on.Transform(), d.Zoom()
			if z != 1 {
				on.SetTransform(t.Mul(geom.Transform2D{X: geom.V2(z, 0), Y: geom.V2(0, z)}))
			}
			paint.FillGap(on, &d.replay.live, i, d.clock, d.options()...)
			on.SetTransform(t)
		}
	}
	d.replay.on = c
	ok := c.ReplayAroundAt(&d.replay.last, p, d.replay.fill)
	d.replay.on = nil
	return ok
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
	for p := n; p != nil; p = p.Parent() {
		if p == d.html {
			return true
		}
	}
	return false
}

// checkKept holds the frame replayed since m to a whole paint of the
// same, under EMBER_UI_KEPT=check (decision 0286): the live parts drawn
// apart, over it, when apart, in their place otherwise.
func (d *Document) checkKept(c *twod.Canvas, m twod.Mark, apart bool) {
	if kept.Now() != kept.Check || kept.Holding() || d.replay.chunk.built {
		return
	}
	var scratch paint.LiveSet
	frame := d.replay.frame
	frame.Time, frame.Live, frame.Apart = d.clock, &scratch, apart
	opts := append(slices.Clone(d.options()), paint.Each(&frame))
	var what string
	var same bool
	kept.Hold(func() {
		what, same = c.SameDrawing(m, func() {
			d.zoomed(c, func() {
				paint.Paint(c, d.inked(), opts...)
				if apart && scratch.Any() {
					paint.PaintLive(c, &scratch, d.clock, d.options()...)
				}
			})
		})
	})
	if !same {
		kept.Differ(what)
	}
}

// drawHeld draws d as a whole paint of the Document round it would, while
// a check paints that one: what d last drew, replayed, its live parts
// over it where they were drawn apart. False when d has no frame to
// replay here, to be drawn as any frame.
func (d *Document) drawHeld(c *twod.Canvas) bool {
	live := &d.replay.live
	switch {
	case c.Replay(&d.replay.last):
		if live.Any() && !d.replay.inPlace {
			d.zoomed(c, func() { paint.PaintLive(c, live, d.clock, d.options()...) })
		}
	case live.Any() && d.replay.inPlace && d.replayAround(c):
	default:
		return false
	}

	return true
}

// chunked reports whether d's whole paints build a chunk: d is the
// window's Document, its viewport scrolls, frames are kept, and the
// last paint drew no background fixed to the viewport, which a chunk
// placed by the scroll would move.
func (d *Document) chunked() bool {
	scrolls := d.framed == nil && d.tree != nil && d.tree.Root.Kind == box.Viewport

	return scrolls && kept.Now() != kept.Off && !d.replay.frame.Fixed
}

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
	if !d.replay.recorded || d.replay.frame.Fixed {
		d.replay.chunk = scrollChunk{}
	}
}
