package shape

// A contextual subtable's machine marks a glyph, and has the marked one or the one it is at swapped by
// one of its lookups.

// setMark has the machine mark the glyph it is at.
const setMark = 0x8000

func newContextMachine(t data) morxMachine {
	const extra = 4

	acts := func(e morxEntry) bool { return e.flags&setMark != 0 || e.first != noIndex || e.second != noIndex }
	actsHere := func(e morxEntry) bool { return e.second != noIndex }

	return newMorxMachine(t, extra, acts, actsHere)
}

// swapInContext runs the machine of s over the run.
func (b *buffer) swapInContext(s *morxSubtable) {
	const lookupsAt = 16
	lookups := s.body.at(int(s.body.u32(lookupsAt)))
	swap := func(index uint16, i int) {
		if index == noIndex {
			return
		}
		lookup := appleLookup(lookups.at(int(lookups.u32(4 * int(index)))))
		if to, ok := lookup.of(b.glyphs[i].ID); ok {
			b.glyphs[i].ID = to
			b.deleted = b.deleted || to == deletedGlyph
		}
	}

	marked, mark := false, 0
	b.follow(s, func(e morxEntry, i int) int {
		if i == len(b.glyphs) && !marked {
			return i // CoreText does nothing here either
		}

		swap(e.first, mark)
		swap(e.second, min(i, len(b.glyphs)-1))
		if e.flags&setMark != 0 {
			marked, mark = true, i
		}

		return i
	})
}
