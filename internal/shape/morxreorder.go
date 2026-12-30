package shape

import "slices"

// A rearrangement subtable's machine marks the first and the last glyph of a stretch, and moves one or
// two glyphs at either end of it to the other.

// What an entry of it has the machine do. Its verb says which glyphs move.
const (
	markFirst = 0x8000
	markLast  = 0x2000
	verbs     = 0x000F
)

// move is how many glyphs go from the start of a stretch to its end and from its end to its start, and
// whether two that go are turned round.
type move struct {
	first, last           int
	turnsFirst, turnsLast bool
}

// moves are those of the verbs, in their order: with A and B the first two, C and D the last, xA for Ax
// and so on to DCxBA for ABxCD.
//
//nolint:gochecknoglobals // a fixed table
var moves = [verbs + 1]move{
	{},
	{first: 1},
	{last: 1},
	{first: 1, last: 1},
	{first: 2},
	{first: 2, turnsFirst: true},
	{last: 2},
	{last: 2, turnsLast: true},
	{first: 1, last: 2},
	{first: 1, last: 2, turnsLast: true},
	{first: 2, last: 1},
	{first: 2, last: 1, turnsFirst: true},
	{first: 2, last: 2},
	{first: 2, last: 2, turnsFirst: true},
	{first: 2, last: 2, turnsLast: true},
	{first: 2, last: 2, turnsFirst: true, turnsLast: true},
}

// maxStretch is how long a stretch may be, HarfBuzz's.
const maxStretch = 64

func newReorderMachine(t data) morxMachine {
	acts := func(e morxEntry) bool { return e.flags&(markFirst|markLast|verbs) != 0 }
	actsHere := func(e morxEntry) bool { return e.flags&markLast != 0 }

	return newMorxMachine(t, 0, acts, actsHere)
}

// reorderApple runs the machine of s over the run.
func (b *buffer) reorderApple(s *morxSubtable) {
	start, end := 0, 0
	b.follow(s, func(e morxEntry, i int) int {
		past := min(i+1, len(b.glyphs))
		if e.flags&markFirst != 0 {
			start = i
		}
		if e.flags&markLast != 0 {
			end = past
		}

		m := moves[e.flags&verbs]
		size := end - start
		if m.first+m.last == 0 || size < m.first+m.last || size > maxStretch {
			return i
		}
		b.mergeClusters(start, past)
		b.mergeClusters(start, end)
		m.apply(b.glyphs[start:end])

		return i
	})
}

func (m move) apply(stretch []Glyph) {
	var ends [4]Glyph
	first, last := ends[:m.first], ends[2:2+m.last]
	copy(first, stretch)
	copy(last, stretch[len(stretch)-m.last:])
	if m.turnsFirst {
		slices.Reverse(first)
	}
	if m.turnsLast {
		slices.Reverse(last)
	}

	copy(stretch[m.last:], stretch[m.first:len(stretch)-m.last])
	copy(stretch, last)
	copy(stretch[len(stretch)-m.first:], first)
}
