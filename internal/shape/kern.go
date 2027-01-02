package shape

import (
	"cmp"
	"slices"
)

// kernPairs are the pairs of glyphs an old kern table kerns horizontally,
// in the order of their keys, and how much room each adds between the two,
// in font units.
type kernPairs []kernPair

type kernPair struct {
	key   uint32
	value int32
}

// kernKey is the key of the pair of left and right: their order is by the
// left glyph, then the right one.
func kernKey(left, right uint16) uint32 { return uint32(left)<<16 | uint32(right) }

// readKern reads the format 0 subtables of a kern table that kern along
// the line: of Microsoft's version 0 and of Apple's version 1.0 (Times on
// macOS), which sfnt cannot read; the values of several add up.
func readKern(t data) kernPairs {
	if len(t) < 4 {
		return nil
	}

	var pairs kernPairs
	switch {
	case t.u32(0) == 0x00010000:
		pairs = appleKern(t)
	case t.u16(0) == 0:
		pairs = microsoftKern(t)
	}

	return pairs.merged()
}

// appleKern are the pairs of a kern table of version 1.0. A vertical, a
// cross-stream and a variation subtable kern nothing along the line.
func appleKern(t data) kernPairs {
	const header = 8
	var pairs kernPairs

	at := header
	for range int(t.u32(4)) {
		length := int(t.u32(at))
		if length < header || at+length > len(t) {
			break
		}

		coverage := t.u16(at + 4)
		alongTheLine := coverage&0xE000 == 0
		format := coverage & 0xFF
		if alongTheLine && format == 0 {
			pairs = pairs.add(t[at+header : at+length])
		}
		at += length
	}

	return pairs
}

// microsoftKern are the pairs of a kern table of version 0. A vertical
// and a cross-stream subtable kern nothing along the line, and one of
// minimums is no kerning. The last reaches to the table's end whatever its
// length says, two bytes that more than 10,920 pairs overflow, as in HarfBuzz.
func microsoftKern(t data) kernPairs {
	const header = 6
	var pairs kernPairs

	at := 4
	count := int(t.u16(2))
	for i := range count {
		length := int(t.u16(at + 2))
		if i == count-1 {
			length = len(t) - at
		}
		if length < header || at+length > len(t) {
			break
		}

		coverage := t.u16(at + 4)
		alongTheLine := coverage&0x7 == 0x1
		format := coverage >> 8
		if alongTheLine && format == 0 {
			pairs = pairs.add(t[at+header : at+length])
		}
		at += length
	}

	return pairs
}

// merged is pairs in order, the values several subtables give a pair added up.
func (pairs kernPairs) merged() kernPairs {
	slices.SortFunc(pairs, kernPair.compare)

	merged := pairs[:0]
	for _, p := range pairs {
		last := len(merged) - 1
		if last >= 0 && merged[last].compare(p) == 0 {
			merged[last].value += p.value
			continue
		}
		merged = append(merged, p)
	}

	return merged
}

func (p kernPair) compare(other kernPair) int { return cmp.Compare(p.key, other.key) }

// add is pairs with those of the format 0 subtable body, after its header. A pair the
// subtable gives twice (Trebuchet MS Bold) counts once, as HarfBuzz, which searches it.
func (pairs kernPairs) add(body data) kernPairs {
	if len(body) < 8 {
		return pairs
	}

	n := min(int(body.u16(0)), (len(body)-8)/6)
	subtable := make(kernPairs, 0, n)
	for i := range n {
		at := 8 + 6*i
		value := int32(int16(body.u16(at + 4))) //nolint:gosec // a signed 16-bit field
		subtable = append(subtable, kernPair{key: kernKey(body.u16(at), body.u16(at+2)), value: value})
	}

	slices.SortStableFunc(subtable, kernPair.compare)
	subtable = slices.CompactFunc(subtable, func(a, b kernPair) bool {
		return a.compare(b) == 0
	})

	return append(pairs, subtable...)
}

// of is the room pairs add between left and right, 0 for no pair.
func (pairs kernPairs) of(left, right uint16) int32 {
	key := kernKey(left, right)
	from, to := 0, len(pairs)
	for from < to {
		middle := (from + to) / 2
		if pairs[middle].key < key {
			from = middle + 1
		} else {
			to = middle
		}
	}
	if from == len(pairs) || pairs[from].key != key {
		return 0
	}

	return pairs[from].value
}

// kernByTable kerns the run by its font's old kern table, as HarfBuzz
// does: each pair as it is seen from left to right, whichever way the run
// is written, the marks and ignorable characters between its glyphs passed
// over. The left glyph's advance takes half of a pair's value, and the
// right one's the rest, drawn that much back.
func (b *buffer) kernByTable() {
	first, end, step := 0, len(b.glyphs), 1
	if b.plan.backwards {
		first, end, step = len(b.glyphs)-1, -1, -1
	}

	left := -1
	for i := first; i != end; i += step {
		if left >= 0 && (b.isMark(i) || b.ignorable(&b.glyphs[i])) {
			continue
		}
		if left >= 0 {
			b.kernPair(&b.glyphs[left], &b.glyphs[i])
		}
		left = i
	}
}

// kernPair kerns left and right, seen side by side.
func (b *buffer) kernPair(left, right *Glyph) {
	value := b.f.kerns.of(left.ID, right.ID)
	half := value >> 1
	rest := value - half

	left.Advance += half
	right.Advance += rest
	right.XOffset += rest
}
