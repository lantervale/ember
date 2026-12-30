package shape

import "slices"

// An insertion subtable's machine marks a glyph, and puts glyphs of its list beside the marked one and
// the one it is at.

// What the flags of an entry say of the glyphs put beside the glyph it is at and beside the marked one:
// how many, and whether they come before it.
const (
	hereBefore   = 0x0800
	markedBefore = 0x0400
	hereCount    = 0x03E0
	hereShift    = 5
	markedCount  = 0x001F
)

func newInsertionMachine(t data) morxMachine {
	const extra = 4

	acts := func(e morxEntry) bool { return e.flags&setMark != 0 || e.first != noIndex || e.second != noIndex }
	actsHere := func(e morxEntry) bool { return e.first != noIndex }

	return newMorxMachine(t, extra, acts, actsHere)
}

// insertApple runs the machine of s over the run.
func (b *buffer) insertApple(s *morxSubtable) {
	const glyphsAt = 16
	list := s.body.at(int(s.body.u32(glyphsAt)))

	mark := 0
	b.follow(s, func(e morxEntry, i int) int {
		here := i
		i += b.putBeside(mark, list, e.second, int(e.flags&markedCount), e.flags&markedBefore != 0)
		if e.flags&setMark != 0 {
			mark = here
		}

		put := b.putBeside(i, list, e.first, int(e.flags&hereCount>>hereShift), e.flags&hereBefore != 0)
		if e.flags&dontAdvance == 0 {
			i += put
		}

		return i
	})
}

// putBeside puts count glyphs of list, from index on, before glyph i or after it, and gives how many it
// put. One past the last glyph they go to the end.
func (b *buffer) putBeside(i int, list data, index uint16, count int, before bool) int {
	const size = 2
	from := size * int(index)
	grown := len(b.glyphs) + count
	if index == noIndex || count == 0 || len(b.glyphs) == 0 || grown > b.limit || from+size*count > len(list) {
		return 0
	}

	at := i
	if i < len(b.glyphs) && !before {
		at++
	}
	like := b.glyphs[min(i, len(b.glyphs)-1)]
	b.glyphs = slices.Insert(b.glyphs, at, make([]Glyph, count)...)
	for k := range count {
		g := &b.glyphs[at+k]
		*g = like
		g.ID = list.u16(from + size*k)
		b.deleted = b.deleted || g.ID == deletedGlyph
	}

	return count
}
