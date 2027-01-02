package svg

import (
	"image"
	"math"
	"slices"
)

// subScanlines is how many lines each row of pixels is sampled on. Along
// a line the coverage is exact; down a row it is the share of lines.
const subScanlines = 1 << subScanlineShift

const subScanlineShift = 4

// scanEdge is an edge of a polygon in pixels, as the lines it crosses: x
// where it meets line k0, dx more for each line down to k1, which it
// does not reach. dir is +1 for an edge going down, -1 up.
type scanEdge struct {
	x, dx  float64
	k0, k1 int32
	dir    int32
}

// coverage finds how much of each pixel the polygons it is given cover,
// under either fill rule. It counts how often the outline winds round
// each sample, so a part covered twice is covered, no more: outlines may
// overlap themselves freely.
type coverage struct {
	clip   image.Rectangle
	edges  []scanEdge
	active []scanEdge
	next   int // the first edge not yet under way
	// ordered is set while the edges under way are known to be sorted along x, and ends is the first line that one
	// of them does not reach.
	ordered bool
	ends    int32
	// acc is each pixel's partial cover on the row under way, and diff the
	// steps of full cover, summed along the row.
	acc, diff []float32
	row       []float32
	// reached are the stretches of the row under way that were touched, from left to right.
	reached []stretch
}

// stretch is the pixels of a row from lo to hi, which is not one of them. Those from solid to open, where there
// are any, are known to be covered whole.
type stretch struct{ lo, hi, solid, open int }

// worthSkipping is the fewest pixels between two stretches that are worth two in place of one.
const worthSkipping = 16

func (c *coverage) reset(clip image.Rectangle) {
	c.clip = clip
	c.edges = c.edges[:0]
}

// add takes the closed polygon pts, moved by m.
func (c *coverage) add(pts []Point, m Matrix) {
	if len(pts) < 3 {
		return
	}
	lo, hi := float64(c.clip.Min.Y*subScanlines), float64(c.clip.Max.Y*subScanlines)
	a := m.Apply(pts[len(pts)-1])
	for _, p := range pts {
		b := m.Apply(p)
		from, to, dir := a, b, int32(1)
		a = b
		if from.Y > to.Y {
			from, to, dir = to, from, -1
		}
		// Line k samples at (k + ½) / subScanlines; an edge owns the
		// lines from its top, included, to its bottom, excluded.
		k0 := math.Ceil(from.Y*subScanlines - 0.5)
		k1 := math.Ceil(to.Y*subScanlines - 0.5)
		if !(k0 < k1) || !(k1 > lo) || !(k0 < hi) { // false for NaN
			continue
		}
		dx := (to.X - from.X) / (to.Y - from.Y) / subScanlines
		x := from.X + ((k0+0.5)/subScanlines-from.Y)*(to.X-from.X)/(to.Y-from.Y)
		if k0 < lo {
			x += (lo - k0) * dx
			k0 = lo
		}
		if math.IsNaN(x) || math.IsNaN(dx) || math.IsInf(x, 0) || math.IsInf(dx, 0) {
			continue
		}
		c.edges = append(c.edges, scanEdge{x: x, dx: dx, k0: int32(k0), k1: int32(math.Min(k1, hi)), dir: dir})
	}
}

// line samples line k: it takes the edges that start there, drops those
// that ended, and adds what lies between the others to the row's cover,
// in the stretches it reached.
func (c *coverage) line(k int32, evenOdd bool) {
	for c.next < len(c.edges) && c.edges[c.next].k0 <= k {
		c.active = append(c.active, c.edges[c.next])
		c.next++
		c.ordered = false
	}
	if !c.ordered || c.ends <= k {
		c.order(k)
	}
	active := c.active
	left, width := float64(c.clip.Min.X), float64(c.clip.Dx())
	winding := int32(0)
	at := 0
	before := math.Inf(-1)
	for i := range active {
		e := &active[i]
		from := e.x
		e.x += e.dx
		if e.x < before {
			c.ordered = false
		}
		before = e.x
		winding += e.dir
		if evenOdd && winding&1 == 0 || winding == 0 || i+1 == len(active) {
			continue
		}
		a, b := from-left, active[i+1].x-left
		if a < 0 {
			a = 0
		}
		if b > width {
			b = width
		}
		if !(a < b) {
			continue
		}
		ia, ib := int(a), int(b)
		at = c.reach(at, stretch{lo: ia, hi: ib + 1})
		if ia == ib {
			c.acc[ia] += float32(b - a)
			continue
		}
		c.acc[ia] += float32(float64(ia+1) - a)
		c.acc[ib] += float32(b - float64(ib))
		c.diff[ia+1]++
		c.diff[ib]--
	}
}

// straight adds the whole row whose first line is first, and reports whether it could: where no edge starts, ends
// or crosses another in it, as in most rows of a long shape, its lines lie between the same edges.
func (c *coverage) straight(first int32, evenOdd bool) bool {
	const last = subScanlines - 1
	if c.next < len(c.edges) && c.edges[c.next].k0 <= first+last {
		return false
	}
	if !c.ordered || c.ends <= first {
		c.order(first)
	}
	if c.ends <= first+last {
		return false
	}
	before := math.Inf(-1)
	for i := range c.active {
		x := c.active[i].x + last*c.active[i].dx
		if x < before {
			return false
		}
		before = x
	}

	winding, inside := int32(0), false
	at, from := 0, stretch{}
	for i := range c.active {
		e := &c.active[i]
		winding += e.dir
		covered := winding != 0 && (!evenOdd || winding&1 != 0)
		if covered != inside {
			lo, hi := c.side(e, covered)
			if covered {
				from = stretch{lo: lo, solid: hi}
			} else if from.lo < c.clip.Dx() {
				from.lo, from.hi, from.open = min(from.lo, lo), max(from.solid, hi), lo
				at = c.reach(at, from)
			}
			inside = covered
		}
		e.x += subScanlines * e.dx
	}
	c.ordered = false

	return true
}

// side adds to a row what lies right of e, or takes it away where e ends what is covered: its lines in the
// row, summed. It returns the first pixel it wrote to, and the one after the last: the step to the pixels right of
// e is in the one after those that e goes through.
func (c *coverage) side(e *scanEdge, starts bool) (int, int) {
	const last = subScanlines - 1
	sign := float32(1)
	if !starts {
		sign = -1
	}
	width := c.clip.Dx()
	x := e.x - float64(c.clip.Min.X)
	end := x + last*e.dx
	left, right := min(x, end), max(x, end)
	if left >= float64(width) {
		return width, width + 1 // where the step of the edge before may be
	}
	if right <= 0 {
		c.diff[0] += sign * subScanlines
		return 0, 1
	}

	if pixel := int(left); left >= 0 && right < float64(pixel+1) {
		// the mean of evenly spaced lines is that of the first and the last
		c.acc[pixel] += sign * float32(subScanlines*(float64(pixel+1)-(x+end)/2))
		c.diff[pixel+1] += sign * subScanlines
		return pixel, pixel + 2
	}
	// the range is of the pixels written: end, which is not summed line by line, may round to one beside them
	lo, hi := width, 0
	for range subScanlines {
		if x >= float64(width) {
			hi = width + 1
		} else {
			from := max(x, 0)
			pixel := int(from)
			lo, hi = min(lo, pixel), max(hi, pixel+2)
			c.acc[pixel] += sign * float32(float64(pixel+1)-from)
			c.diff[pixel+1] += sign
		}
		x += e.dx
	}

	return lo, hi
}

// order drops the edges under way that line k is past, and sorts the others along x. Edges cross seldom from
// one line to the next, so they are nearly sorted.
func (c *coverage) order(k int32) {
	active := c.active
	keep := 0
	c.ends = math.MaxInt32
	for i := range active {
		e := active[i]
		if e.k1 <= k {
			continue
		}
		c.ends = min(c.ends, e.k1)
		j := keep
		for ; j > 0 && active[j-1].x > e.x; j-- {
			active[j] = active[j-1]
		}
		active[j] = e
		keep++
	}
	c.active = active[:keep]
	c.ordered = true
}

// reach adds more to the stretches reached, joined with those close to it. A line comes from left to right: at is
// the stretch its last pixels went to, and what is returned that of these.
func (c *coverage) reach(at int, more stretch) int {
	for at < len(c.reached) && c.reached[at].hi+worthSkipping < more.lo {
		at++
	}
	if at == len(c.reached) || more.hi+worthSkipping < c.reached[at].lo {
		c.reached = slices.Insert(c.reached, at, more)
		return at
	}

	in := &c.reached[at]
	in.solid, in.open = 0, 0
	in.lo = min(in.lo, more.lo)
	if more.hi <= in.hi {
		return at
	}
	in.hi = more.hi
	for at+1 < len(c.reached) && c.reached[at+1].lo <= in.hi+worthSkipping {
		in.hi = max(in.hi, c.reached[at+1].hi)
		c.reached = slices.Delete(c.reached, at+1, at+2)
	}

	return at
}

// fill gives emit the stretches of each row that the polygons cover, from
// left to right: y, the first pixel x0, and the cover, 0–1, of the pixels
// from there. What lies between two of a row, as between the arms of a
// curve, is not covered.
func (c *coverage) fill(evenOdd bool, emit func(y, x0 int, cover []float32)) {
	if len(c.edges) == 0 {
		return
	}
	slices.SortFunc(c.edges, func(a, b scanEdge) int { return int(a.k0) - int(b.k0) })
	w := c.clip.Dx()
	if cap(c.acc) < w+1 {
		c.acc, c.diff, c.row = make([]float32, w+1), make([]float32, w+1), make([]float32, w)
	}
	c.acc, c.diff = c.acc[:w+1], c.diff[:w+1]
	c.next, c.active = 0, c.active[:0]
	for y := int(c.edges[0].k0) >> subScanlineShift; y < c.clip.Max.Y; y++ {
		if len(c.active) == 0 {
			if c.next == len(c.edges) {
				return
			}
			y = max(y, int(c.edges[c.next].k0)>>subScanlineShift)
		}
		c.reached = c.reached[:0]
		first := int32(y << subScanlineShift) //nolint:gosec // rows are within an image
		if !c.straight(first, evenOdd) {
			for k := range int32(subScanlines) {
				c.line(first+k, evenOdd)
			}
		}
		for _, part := range c.reached {
			emit(y, c.clip.Min.X+part.lo, c.covered(part))
		}
	}
}

// covered is the cover of the pixels of part, summed from what its lines
// left there, which is cleared for the next row.
func (c *coverage) covered(part stretch) []float32 {
	end := min(part.hi, c.clip.Dx()) // a line may end just past the last pixel, in no part of it
	row := c.row[:end-part.lo]
	if part.open-part.solid < worthSkipping {
		c.sum(row, part.lo, part.hi, 0)
		return row
	}

	solid, open := part.solid-part.lo, min(part.open, end)-part.lo
	c.sum(row[:solid], part.lo, part.solid, 0)
	whole := row[solid:open]
	whole[0] = 1
	for done := 1; done < len(whole); done *= 2 {
		copy(whole[done:], whole[:done])
	}
	c.sum(row[open:], part.open, part.hi, subScanlines)

	return row
}

// sum is the cover of the pixels of the row from lo, into into, where before of the lines cover what is left of
// them. It clears up to hi.
func (c *coverage) sum(into []float32, lo, hi int, before float32) {
	acc, diff := c.acc[lo:hi], c.diff[lo:hi]
	for i := range into {
		before += diff[i]
		into[i] = min((acc[i]+before)/subScanlines, 1)
	}
	clear(acc)
	clear(diff)
}
