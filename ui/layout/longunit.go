package layout

// lastNarrowing is the last piece of a content of negative width, -1 for
// none: past it, the pen only moves on. It is found once for the pieces a
// breaker reads, those of the first line or of the others.
type lastNarrowing struct {
	of *piece
	at int
}

// in is the last piece of ps of negative width.
func (n *lastNarrowing) in(ps []piece) int {
	if n.of == &ps[0] {
		return n.at
	}

	n.of, n.at = &ps[0], -1
	for k := range ps {
		if ps[k].width < 0 {
			n.at = k
		}
	}

	return n.at
}

// overflow is where the unit starting at word i, first on its line, can
// stop being read: at an emergency break past width with another one
// before it. The unit is then wider than width whatever is left of it, and
// the line breaks inside what was read, so it costs what it holds and not
// the rest of a long word. It is false where only the whole unit tells.
func (b *breaker) overflow(i int, width float32) (int, bool) {
	c := b.c
	if !b.empty || c.pieces[i].kind != word || c.pieces[i].han != nil {
		return 0, false
	}

	at := c.opened(i)
	breaks := false
	for k := i; k < len(c.pieces); k++ {
		switch c.pieces[k].kind {
		case word:
		case emergency:
			if breaks && at.end() > width {
				return k + 1, k > b.narrowing.in(c.pieces)
			}
			breaks = true
		case gap, breakHere, newline, atomic, edge, marker, anchor, tab, softHyphen:
			return 0, false
		}
		at.step(c.pieces[k], 0)
	}

	return 0, false
}
