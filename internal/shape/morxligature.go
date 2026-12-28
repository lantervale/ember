package shape

// The machine a ligature subtable is: it reads the run glyph by glyph, by the class of
// each, and keeps on a stack those that may join. Its actions take them off it again, last
// first, and add up where the ligature's glyph is.

// The states and classes every machine has.
const (
	startOfText = 0

	endOfText    = 0
	outOfBounds  = 1
	deletedClass = 2

	// maxClasses is more than any font has.
	maxClasses = 1 << 12
)

// What an entry has the machine do.
const (
	setComponent  = 0x8000
	dontAdvance   = 0x4000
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

type morxMachine struct {
	classes int
	classOf data
	// known are the classes of the font's glyphs, by their number.
	known                                []uint16
	states, entries, actions, parts, ids data
}

type morxEntry struct {
	state         int
	flags, action uint16
}

func newMorxMachine(t data) morxMachine {
	table := func(at int) data { return t.at(int(t.u32(at))) }

	return morxMachine{
		classes: int(t.u32(0)),
		classOf: table(4),
		states:  table(8),
		entries: table(12),
		actions: table(16),
		parts:   table(20),
		ids:     table(24),
	}
}

func (m *morxMachine) class(g uint16) int {
	if g == deletedGlyph {
		return deletedClass
	}
	if int(g) >= len(m.known) {
		return outOfBounds
	}

	return int(m.known[g])
}

func (m *morxMachine) entry(state, class int) morxEntry {
	const size = 6
	at := size * int(m.states.u16(2*(state*m.classes+class)))

	return morxEntry{
		state:  int(m.entries.u16(at)),
		flags:  m.entries.u16(at + 2),
		action: m.entries.u16(at + 4),
	}
}

// whole reports whether m has the classes every machine has, and no more than a font may.
func (m *morxMachine) whole() bool {
	const predefinedClasses = 4

	return m.classes >= predefinedClasses && m.classes <= maxClasses
}

// ligateApple runs the machine of s over the run. The glyphs a ligature takes in stay in
// their places, deleted, for the subtables after it to see, as in HarfBuzz.
func (b *buffer) ligateApple(s *morxSubtable) {
	m := &s.machine

	var stack ligatureStack
	state := startOfText
	// a machine that never moves on is moved on
	patience := b.limit
	for i := 0; ; {
		if state == startOfText {
			for i < len(b.glyphs) && !s.starts.has(b.glyphs[i].ID) {
				i++
			}
			if i == len(b.glyphs) {
				return
			}
		}
		class := endOfText
		if i < len(b.glyphs) {
			class = m.class(b.glyphs[i].ID)
		}
		e := m.entry(state, class)
		if e.flags&setComponent != 0 {
			stack.push(i)
		}
		if e.flags&performAction != 0 && i < len(b.glyphs) {
			b.actApple(m, int(e.action), &stack)
		}
		state = e.state
		if i == len(b.glyphs) {
			return
		}
		patience--
		if e.flags&dontAdvance == 0 || patience < 0 {
			i++
		}
	}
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
func (b *buffer) actApple(m *morxMachine, action int, stack *ligatureStack) {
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
