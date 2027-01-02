package paint

import (
	"math"
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// extent is what a rectangle takes of one axis.
type extent struct{ from, to float32 }

func extentAcross(r geom.Rect) extent { return extent{r.X, r.X + r.W} }

func extentDown(r geom.Rect) extent { return extent{r.Y, r.Y + r.H} }

// inside reports whether e lies in o, off its ends by the rounding of an ink at least.
func (e extent) inside(o extent) bool { return e.from-inkSlack >= o.from && e.to+inkSlack <= o.to }

// carried is something drawn, or a clip, where the paint had it and where it stands now.
type carried struct{ was, now extent }

// with reports whether c and o moved as one, neither longer nor shorter than it was.
func (c carried) with(o carried) bool {
	starts := (c.now.from - c.was.from) - (o.now.from - o.was.from)
	ends := (c.now.to - c.was.to) - (o.now.to - o.was.to)

	return math.Abs(float64(starts)) <= pixelNoise && math.Abs(float64(ends)) <= pixelNoise
}

// cutAlike reports whether clip cuts of drawn now what it cut at the paint: they moved together, or
// it cuts nothing of it in either place.
func (c carried) cutAlike(clip carried) bool {
	if c.with(clip) {
		return true
	}

	return c.was.inside(clip.was) && c.now.inside(clip.now)
}

// cutAlike reports whether the clips of its page round the box of k, along the axes asked about,
// cut of it where it stands now what they cut at the paint. Its recording holds them, and takes
// them along as it is placed, where they move with the page.
func (l *LiveSet) cutAlike(k *chunk, across, down bool) bool {
	b := k.part.e.b
	if k.part.transformed || !inkHoldsAll(b) {
		return false
	}

	inkAt := func(at geom.Vec2) geom.Rect {
		return geom.Rect{X: at.X + b.Ink.X, Y: at.Y + b.Ink.Y, W: b.Ink.W, H: b.Ink.H}
	}
	was, now := inkAt(k.part.e.at), inkAt(At(b, l.scale))

	for c := k.part.e.clip; c != nil; c = c.parent {
		if c.by != nil && c.by.Kind == box.Viewport {
			continue
		}
		if c.by == nil || c.shape != nil || c.cssClip || c.radii != (radii{}) || c.xf != k.part.xf {
			return false
		}
		clip, cuts := clipRect(c.by, At(c.by, l.scale))
		if !cuts {
			return false
		}

		drawnAcross := carried{extentAcross(was), extentAcross(now)}
		drawnDown := carried{extentDown(was), extentDown(now)}
		if across && !drawnAcross.cutAlike(carried{extentAcross(c.rect), extentAcross(clip)}) {
			return false
		}
		if down && !drawnDown.cutAlike(carried{extentDown(c.rect), extentDown(clip)}) {
			return false
		}
	}

	return true
}

// inkHoldsAll reports whether b's ink bounds what the chunk of b draws: it says nothing of a loose
// box under it, but where b cuts all it holds to itself. A fixed box under it is a chunk apart.
func inkHoldsAll(b *box.Box) bool {
	loose := func(c *box.Box) bool { return c.Loose }
	if !slices.ContainsFunc(b.Children, loose) {
		return true
	}
	if shown(b).ClipMargin != (computed.ClipMargin{}) {
		return false
	}
	own, cuts := clipRect(b, geom.Vec2{})

	return cuts && own.W < unbounded && own.H < unbounded
}
