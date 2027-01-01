package svg

import "math"

// saidLength is the length that the author of an element of props says its path has: the dashes along it
// and where its text starts are measured by it. One that is no number is 0, as Chrome has it, and one below
// 0 is not said.
func saidLength(props map[string]string) (float64, bool) {
	written, has := props["pathLength"]
	if !has {
		return 0, false
	}

	said, ok := number(written)
	if !ok {
		return 0, true
	}

	return said, said >= 0
}

// length is how long p is, along all its subpaths.
func (p Path) length() float64 {
	// fine is how many pixels wide the path is measured at.
	const fine = 2000
	box, ok := p.Bounds()
	if !ok {
		return 0
	}

	scale := fine / math.Max(box.W, box.H)
	total := 0.0
	for _, sub := range flatten(p, scale, 0) {
		total += sub.length()
	}

	return total
}

// length is how long s is, back to its start where it is closed.
func (s *subpath) length() float64 {
	total := 0.0
	for i := 1; i < len(s.pts); i++ {
		total += s.pts[i].sub(s.pts[i-1]).len()
	}
	if s.closed {
		total += s.pts[0].sub(s.pts[len(s.pts)-1]).len()
	}

	return total
}

// dashedFor is st with its dashes, and where they begin, measured along path as if it were said long. Those
// of a path of no length are longer than any: the line is whole.
func (st *style) dashedFor(path Path, said float64) *style {
	scaled := *st
	if said == 0 {
		scaled.dashes = nil
		return &scaled
	}

	by := path.length() / said
	scaled.dashOffset *= by
	scaled.dashes = make([]float64, len(st.dashes))
	for i, dash := range st.dashes {
		scaled.dashes[i] = dash * by
	}

	return &scaled
}
