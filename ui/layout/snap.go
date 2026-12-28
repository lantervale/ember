package layout

import (
	"math"

	"github.com/lantervale/ember/ui/internal/box"
)

// unitsPerPoint is Chrome's layout unit, 1/64 of a device pixel, in points: with the
// device scale zoomed into layout, a point holds 64 × scale units.
func unitsPerPoint(fonts box.Fonts) float32 { return 64 * PixelsPerPoint(fonts) }

// PixelsPerPoint is the device pixels per point fonts measure at, 1 when
// they don't say.
func PixelsPerPoint(fonts box.Fonts) float32 {
	if s, ok := fonts.(interface{ Scale() float32 }); ok && s.Scale() > 0 {
		return s.Scale()
	}
	return 1
}

// snapUp is w rounded up to the layout unit, Blink's LayoutUnit::FromFloatCeil.
func snapUp(w, unit float32) float32 {
	return float32(math.Ceil(float64(w*unit))) / unit
}

// floorToUnit is v rounded down to the layout unit, Blink's LayoutUnit::FromFloatFloor.
func floorToUnit(v, unit float32) float32 {
	return float32(math.Floor(float64(v*unit))) / unit
}

// halfOf is half of the free room beside what is centred, cut to the layout unit
// towards zero as Blink's LayoutUnit division. A half within a hair of a whole unit
// is that unit: Blink's rooms are whole units, a float32's a hair off them.
func halfOf(free, unit float32) float32 {
	const hair = 1.0 / 64

	units := float64(free*unit) / 2
	whole := math.Trunc(units + math.Copysign(hair, units))

	return float32(whole) / unit
}

// roomToFit is how wide what stands on a line of width may be: width cut to the
// layout unit and one unit more, Blink's AvailableWidthToFit, since each item is
// rounded up.
func roomToFit(width, unit float32) float32 {
	if width >= unbounded {
		return width
	}

	return floorToUnit(width, unit) + 1/unit
}

// pen walks a line's pieces as Chrome places them: one run's text on the line is one
// item, whose width is its shaped width rounded up to the layout unit (ShapeResult's
// SnappedWidth), so at each item's end the pen jumps to its snapped end; within it,
// positions stay as shaped, and justify's gaps come after the rounding. Edges, atoms,
// markers and anchors are items of their own.
type pen struct {
	unit  float32
	start float32
	// raw sums a run's words in full precision: a hundred thousand of them
	// drift by thousands of points in a float32.
	raw   float64
	extra float32
	run   int
	// origin is where the line starts, which tab stops are measured from.
	origin float32
}

func newPen(unit, x float32) pen { return pen{unit: unit, start: x, run: -1, origin: x} }

func isText(k pieceKind) bool {
	return k == word || k == gap || k == emergency || k == breakHere || k == softHyphen
}

// at is where the next piece starts.
func (p *pen) at() float32 { return p.start + float32(p.raw) + p.extra }

// close ends the open text item at its snapped end.
func (p *pen) close() {
	if p.run >= 0 {
		p.start += snapUp(float32(p.raw), p.unit) + p.extra
		p.raw, p.extra, p.run = 0, 0, -1
	}
}

// step places q, a gap and the places in q widened by perGap when justified, and returns
// where it starts.
func (p *pen) step(q piece, perGap float32) float32 {
	before := perGap * float32(q.roomBefore())
	after := perGap*float32(len(q.room)) - before
	if !isText(q.kind) {
		p.close()
		p.start += before
		at := p.start
		if q.kind == tab && q.stop > 0 {
			p.start += tabAdvance(at-p.origin, q.stop, q.least)
		} else if q.kind != newline {
			p.start += q.width + after
		}
		return at
	}
	if q.run != p.run {
		p.close()
		p.run = q.run
	}
	p.extra += before
	at := p.at()
	p.raw += float64(q.width)
	p.extra += after
	if q.widens() {
		p.extra += perGap
	}
	return at
}

// tabAdvance is how far a tab at x from its line's start goes: to the next stop, a
// multiple of stop, or to the one after where that is nearer than least, as Chrome's
// Font::TabWidth. No stop, under tab-size: 0, is no width.
func tabAdvance(x, stop, least float32) float32 {
	if stop <= 0 {
		return 0
	}
	d := stop - float32(math.Mod(float64(x), float64(stop)))
	if d < least {
		d += stop
	}
	return d
}

// end is where the line ends once its last item is closed.
func (p pen) end() float32 {
	p.close()
	return p.start
}
