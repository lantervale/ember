package shape

import "sort"

// appleLookup is a lookup table of Apple's: a value of 16 bits for some of a font's
// glyphs, in one of its formats.
type appleLookup data

// The formats of an appleLookup.
const (
	eachGlyph      = 0
	segmentValue   = 2
	segmentValues  = 4
	singleGlyphs   = 6
	trimmedArray   = 8
	trimmedSized   = 10
	noGlyph        = 0xFFFF
	lookupHeader   = 12
	trimmedAt      = 6
	trimmedSizedAt = 8
)

// of is the value of glyph g, false for a glyph the table has none for.
func (t appleLookup) of(g uint16) (uint16, bool) {
	d := data(t)
	switch d.u16(0) {
	case eachGlyph:
		return d.has16(2 + 2*int(g))
	case segmentValue, segmentValues:
		return t.inSegment(g)
	case singleGlyphs:
		size, n := t.units()
		i := sort.Search(n, func(i int) bool { return d.u16(lookupHeader+size*i) >= g })
		if i < n && d.u16(lookupHeader+size*i) == g && g != noGlyph {
			return d.has16(lookupHeader + size*i + 2)
		}
	case trimmedArray:
		first, n := d.u16(2), d.u16(4)
		if g >= first && g-first < n {
			return d.has16(trimmedAt + 2*int(g-first))
		}
	case trimmedSized:
		first, n := d.u16(4), d.u16(6)
		if g >= first && g-first < n {
			return d.sized(trimmedSizedAt, int(d.u16(2)), int(g-first))
		}
	}

	return 0, false
}

// units is the size of an entry of the binary search formats, and how many there are.
func (t appleLookup) units() (int, int) {
	d := data(t)
	size, n := int(d.u16(2)), int(d.u16(4))
	if size == 0 {
		return 0, 0
	}

	return size, min(n, (len(d)-min(lookupHeader, len(d)))/size)
}

// inSegment is of in the segments of glyphs, each with one value or an array of them.
func (t appleLookup) inSegment(g uint16) (uint16, bool) {
	d := data(t)
	size, n := t.units()
	i := sort.Search(n, func(i int) bool { return d.u16(lookupHeader+size*i) >= g })
	at := lookupHeader + size*i
	if i == n || g < d.u16(at+2) || g == noGlyph {
		return 0, false
	}
	if d.u16(0) == segmentValue {
		return d.has16(at + 4)
	}

	return d.has16(int(d.u16(at+4)) + 2*int(g-d.u16(at+2)))
}

// each calls fn with every glyph of a font of glyphs the table has a value for, each glyph
// once: the entries go up in it, and one of a damaged font that goes back is passed over.
func (t appleLookup) each(glyphs int, fn func(g, value uint16)) {
	d := data(t)
	next := 0
	reach := func(first, last int) {
		for g := max(first, next); g <= min(last, glyphs-1); g++ {
			id := uint16(g) //nolint:gosec // a font has at most 65,535 glyphs
			if v, ok := t.of(id); ok {
				fn(id, v)
			}
			next = g + 1
		}
	}

	switch d.u16(0) {
	case eachGlyph:
		reach(0, len(d)/2)
	case segmentValue:
		size, n := t.units()
		for i := range n {
			at := lookupHeader + size*i
			first, last, value := int(d.u16(at+2)), int(d.u16(at)), d.u16(at+4)
			for g := max(first, next); g <= min(last, glyphs-1); g++ {
				fn(uint16(g), value) //nolint:gosec // a font has at most 65,535 glyphs
				next = g + 1
			}
		}
	case segmentValues:
		size, n := t.units()
		for i := range n {
			at := lookupHeader + size*i
			reach(int(d.u16(at+2)), int(d.u16(at)))
		}
	case singleGlyphs:
		size, n := t.units()
		for i := range n {
			g := int(d.u16(lookupHeader + size*i))
			reach(g, g)
		}
	case trimmedArray:
		reach(int(d.u16(2)), int(d.u16(2))+min(int(d.u16(4)), len(d))-1)
	case trimmedSized:
		reach(int(d.u16(4)), int(d.u16(4))+min(int(d.u16(6)), len(d))-1)
	}
}

// has16 is the 16 bits at at, false past the end.
func (d data) has16(at int) (uint16, bool) {
	if at < 0 || at+2 > len(d) {
		return 0, false
	}

	return d.u16(at), true
}

// sized is value i of an array at at of values of size bytes, its low 16 bits.
func (d data) sized(at, size, i int) (uint16, bool) {
	at += size * i
	switch size {
	case 1:
		if at < len(d) {
			return uint16(d[at]), true
		}
	case 2, 4, 8:
		return d.has16(at + size - 2)
	}

	return 0, false
}
