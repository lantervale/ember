package shape

// The machine that a subtable of morx is, of every kind but the swap of one glyph: it reads the run
// glyph by glyph, by the class of each, and does to it what the entry of its state and that class says.

// The states and classes every machine has.
const (
	startOfText = 0

	endOfText    = 0
	outOfBounds  = 1
	deletedClass = 2

	// maxClasses is more than any font has.
	maxClasses = 1 << 12
	// maxCells is how many entries are looked at to know whether the words of a line stand apart.
	maxCells = 1 << 16
)

// dontAdvance has the machine read the same glyph again, in its next state.
const dontAdvance = 0x4000

// noIndex is an index of an entry that says nothing.
const noIndex = 0xFFFF

type morxMachine struct {
	classes int
	classOf data
	// known are the classes of the font's glyphs, by their number.
	known           []uint16
	states, entries data
	// size is that of an entry, by what the kind puts after its state and its flags.
	size int
	// acts reports whether an entry does more than go to its state, and actsHere whether it does
	// something to the glyph it is at, or beside it.
	acts, actsHere func(e morxEntry) bool
	// ties is whether the end of the text and a glyph the machine has no class for are not the same to
	// it: a word is then not shaped apart from the space beside it.
	ties bool
	// anywhere is whether it may begin at a glyph of no class, or at the end of the text. A run without
	// a glyph of its starts is passed over all the same, as in HarfBuzz.
	anywhere bool
}

// morxEntry is what a machine does at a glyph. first and second are what the kind has there: an
// action, or one index for the glyph marked and one for this one.
type morxEntry struct {
	state                int
	flags, first, second uint16
}

// newMorxMachine is the machine of the subtable t, whose entries have extra bytes of the kind's own.
func newMorxMachine(t data, extra int, acts, actsHere func(e morxEntry) bool) morxMachine {
	const entryHeader = 4
	table := func(at int) data { return t.at(int(t.u32(at))) }

	return morxMachine{
		classes: int(t.u32(0)),
		classOf: table(4),
		states:  table(8),
		entries: table(12),
		size:    entryHeader + extra,

		acts:     acts,
		actsHere: actsHere,
	}
}

func (m *morxMachine) class(g uint16) int {
	if g == deletedGlyph {
		return deletedClass
	}
	if int(g) < len(m.known) {
		return int(m.known[g])
	}
	// no glyph of the font: Zapfino has some stand for others between two subtables
	if class, ok := appleLookup(m.classOf).of(g); ok && int(class) < m.classes {
		return int(class)
	}

	return outOfBounds
}

func (m *morxMachine) entry(state, class int) morxEntry {
	at := m.size * int(m.states.u16(2*(state*m.classes+class)))
	e := morxEntry{
		state: int(m.entries.u16(at)),
		flags: m.entries.u16(at + 2),
	}
	if m.size > 4 {
		e.first = m.entries.u16(at + 4)
	}
	if m.size > 6 {
		e.second = m.entries.u16(at + 6)
	}

	return e
}

// whole reports whether m has the classes every machine has, and no more than a font may.
func (m *morxMachine) whole() bool {
	const predefinedClasses = 4

	return m.classes >= predefinedClasses && m.classes <= maxClasses
}

// begins reports whether m does anything at a glyph of class while the run has given it nothing yet.
func (m *morxMachine) begins(class int) bool {
	e := m.entry(startOfText, class)

	return e.state != startOfText || m.acts(e)
}

// read has m know the classes of a font of glyphs, and starts be those it may begin at.
func (m *morxMachine) read(glyphs int, starts *glyphSet) {
	if !m.whole() {
		return
	}

	begins := make([]bool, m.classes)
	for class := range begins {
		begins[class] = m.begins(class)
	}
	m.known = make([]uint16, glyphs)
	for g := range m.known {
		m.known[g] = outOfBounds
	}
	appleLookup(m.classOf).each(deletedGlyph, func(g, class uint16) {
		if int(class) >= m.classes {
			return
		}
		if int(g) < glyphs {
			m.known[g] = class
		}
		if begins[class] {
			starts.add(g)
		}
	})
	if begins[deletedClass] {
		starts.add(deletedGlyph)
	}

	m.anywhere = begins[outOfBounds] || begins[endOfText]
	m.ties = m.tellsEndFromOthers()
}

// tellsEndFromOthers reports whether in some state that m can come to, the end of the text and a glyph
// of no class have it do two things, or leave it in the middle of something.
func (m *morxMachine) tellsEndFromOthers() bool {
	seen := map[int]bool{startOfText: true}
	next := []int{startOfText}
	for cells := 0; len(next) > 0; cells += m.classes {
		if cells > maxCells {
			return true
		}
		state := next[len(next)-1]
		next = next[:len(next)-1]

		end, other := m.entry(state, endOfText), m.entry(state, outOfBounds)
		same := end.first == other.first && end.second == other.second && m.acts(end) == m.acts(other)
		// at the end of the text there is no glyph for it: it does nothing, or something to the last one
		if !same || other.state != startOfText || m.actsHere(other) {
			return true
		}
		for class := range m.classes {
			if to := m.entry(state, class).state; !seen[to] {
				seen[to] = true
				next = append(next, to)
			}
		}
	}

	return false
}

// follow has the machine of s go over the run. turn does what an entry says at glyph i, which may be
// one past the last, and gives the place of that glyph after it.
func (b *buffer) follow(s *morxSubtable, turn func(e morxEntry, i int) int) {
	m := &s.machine
	if !m.whole() {
		return
	}

	state := startOfText
	// a machine that never moves on is moved on
	patience := b.limit
	for i := 0; ; {
		if state == startOfText && !m.anywhere {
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
		i = turn(e, i)
		state = e.state
		if i >= len(b.glyphs) {
			return
		}
		patience--
		if e.flags&dontAdvance == 0 || patience < 0 {
			i++
		}
	}
}
