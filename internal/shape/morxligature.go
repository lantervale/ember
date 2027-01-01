package shape

// A ligature subtable's machine keeps on a stack the glyphs that may join. Its actions take them off it
// again, last first, and add up where the ligature's glyph is.

// What an entry of it has the machine do.
const (
	setComponent  = 0x8000
	performAction = 0x2000
)

// What an action says besides how far the glyph's part of the sum is from the glyph.
const (
	lastAction   = 0x80000000
	storeAction  = 0x40000000
	actionOffset = 0x3FFFFFFF
	offsetSign   = 0x20000000
)

// maxComponents is how many glyphs the stack holds, HarfBuzz's.
const maxComponents = 64

func newLigatureMachine(t data) morxMachine {
	const extra = 2

	acts := func(e morxEntry) bool { return e.flags&(setComponent|performAction) != 0 }
	actsHere := func(e morxEntry) bool { return e.flags&performAction != 0 }

	return newMorxMachine(t, extra, acts, actsHere)
}

// ligatures are the tables beside the machine: the actions, the part of each glyph in the sum, and the
// glyphs made.
type ligatures struct{ actions, parts, ids data }

func ligaturesOf(t data) ligatures {
	table := func(at int) data { return t.at(int(t.u32(at))) }

	return ligatures{actions: table(16), parts: table(20), ids: table(24)}
}

// ligateApple runs the machine of s over the run. The glyphs a ligature takes in stay in
// their places, deleted, for the subtables after it to see, as in HarfBuzz.
func (b *buffer) ligateApple(s *morxSubtable) {
	made := ligaturesOf(s.body)
	var stack ligatureStack
	b.follow(s, func(e morxEntry, i int) int {
		if e.flags&setComponent != 0 {
			stack.push(i)
		}
		if e.flags&performAction != 0 && i < len(b.glyphs) {
			b.actApple(&made, int(e.first), &stack)
		}

		return i
	})
}

// ligatureStack is where the glyphs that may join stand in the run.
type ligatureStack struct {
	at [maxComponents]int
	n  int
}

func (s *ligatureStack) push(i int) {
	if s.n > 0 && s.top() == i {
		return
	}
	s.at[s.n%maxComponents] = i
	s.n++
}

func (s *ligatureStack) top() int { return s.at[(s.n-1)%maxComponents] }

// actApple takes glyphs off stack by the actions from the action-th, and puts the ligature
// they make in place of the last taken.
func (b *buffer) actApple(m *ligatures, action int, stack *ligatureStack) {
	const size = 4
	sum := 0
	for cursor := stack.n; ; action++ {
		if cursor == 0 {
			stack.n = 0
			return
		}
		cursor--
		at := stack.at[cursor%maxComponents]

		if size*action+size > len(m.actions) {
			return
		}
		what := m.actions.u32(size * action)
		part, ok := m.parts.has16(2 * (int(b.glyphs[at].ID) + signedOffset(what)))
		if !ok {
			return
		}
		sum += int(part)

		if what&(storeAction|lastAction) != 0 {
			id, known := m.ids.has16(2 * sum)
			if !known {
				return
			}
			b.glyphs[at].ID = id
			b.deleted = b.deleted || id == deletedGlyph
			end := stack.top()
			for ; stack.n-1 > cursor; stack.n-- {
				b.glyphs[stack.top()].ID = deletedGlyph
				b.deleted = true
			}
			b.mergeClusters(at, end+1)
		}
		if what&lastAction != 0 {
			return
		}
	}
}

// signedOffset is the offset of 30 bits an action holds.
func signedOffset(action uint32) int {
	offset := action & actionOffset
	if offset&offsetSign != 0 {
		return int(offset) - (actionOffset + 1)
	}

	return int(offset)
}
