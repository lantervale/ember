package shape

import (
	"cmp"
	"slices"
)

// kernPairs are the pairs of glyphs an old kern table kerns horizontally,
// by left and right glyph, and what each adds to the left one's advance,
// in font units.
type kernPairs []kernPair

type kernPair struct {
	left, right uint16
	value       int32
}

// readKern reads the format 0 subtables of a kern table that kern along
// the line: of Microsoft's version 0 and of Apple's version 1.0 (Times on
// macOS), which sfnt cannot read; the values of several add up.
func readKern(t data) kernPairs {
	if len(t) < 4 {
		return nil
	}
	var pairs kernPairs
	if t.u32(0) == 0x00010000 {
		at := 8
		for range int(t.u32(4)) {
			length, coverage := int(t.u32(at)), t.u16(at+4)
			if length < 8 || at+length > len(t) {
				break
			}
			// vertical, cross-stream and variation subtables kern nothing along the line
			if coverage&0xE000 == 0 && coverage&0xFF == 0 {
				pairs = pairs.add(t[at+8 : at+length])
			}
			at += length
		}
	} else if t.u16(0) == 0 {
		at := 4
		for range int(t.u16(2)) {
			length, coverage := int(t.u16(at+2)), t.u16(at+4)
			if length < 6 || at+length > len(t) {
				break
			}
			// horizontal, of format 0, kerning rather than giving minimums or a cross-stream shift
			if coverage&0x7 == 0x1 && coverage>>8 == 0 {
				pairs = pairs.add(t[at+6 : at+length])
			}
			at += length
		}
	}
	slices.SortFunc(pairs, func(a, b kernPair) int {
		return cmp.Or(cmp.Compare(a.left, b.left), cmp.Compare(a.right, b.right))
	})

	merged := pairs[:0]
	for _, p := range pairs {
		last := len(merged) - 1
		if last >= 0 && merged[last].left == p.left && merged[last].right == p.right {
			merged[last].value += p.value
			continue
		}
		merged = append(merged, p)
	}

	return merged
}

// add is pairs with those of the format 0 subtable body, after its header.
func (pairs kernPairs) add(body data) kernPairs {
	if len(body) < 8 {
		return pairs
	}
	n := min(int(body.u16(0)), (len(body)-8)/6)
	for i := range n {
		at := 8 + 6*i
		value := int32(int16(body.u16(at + 4)))
		pairs = append(pairs, kernPair{left: body.u16(at), right: body.u16(at + 2), value: value})
	}

	return pairs
}

// of is what pairs add to left's advance before right, 0 for no pair.
func (pairs kernPairs) of(left, right uint16) int32 {
	i, found := slices.BinarySearchFunc(pairs, kernPair{left: left, right: right}, func(a, b kernPair) int {
		return cmp.Or(cmp.Compare(a.left, b.left), cmp.Compare(a.right, b.right))
	})
	if !found {
		return 0
	}

	return pairs[i].value
}
