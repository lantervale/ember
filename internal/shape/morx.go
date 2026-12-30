package shape

import (
	"slices"
)

// Apple's extended glyph metamorphosis table, morx, as HarfBuzz applies it: chains of
// subtables that swap and join glyphs in place of GSUB, each turned on and off by the
// features of its chain. A face of the machine alone has it read (ParseInstalled): Chrome
// lets none of a page's own fonts through with it.
//
// Two of its five kinds are read, the ligatures and the swaps of one glyph. A run that
// turns on a subtable of another kind is shaped without the table: half of it would show
// less than none.

// The kinds of a subtable.
const (
	morxLigature = 2
	morxSwap     = 4
	morxKind     = 0xFF
)

// What a subtable's coverage says besides its kind: the lines it is for, and the order it
// takes the glyphs in.
const (
	morxVertical  = 0x80000000
	morxBackwards = 0x40000000
	morxAllLines  = 0x20000000
	morxLogical   = 0x10000000
)

// maxSubtables is more than any font has. Each may be asked of every glyph as a plan is
// made, so a damaged font of many is not read.
const maxSubtables = 512

// deletedGlyph stands for a glyph a ligature took in, until the run is placed.
const deletedGlyph = 0xFFFF

// morxTable is a font's morx table.
type morxTable struct {
	chains []morxChain
	// kinds is feat, which tells the kinds of features the font has.
	kinds data
	// glyphs is how many the font has.
	glyphs int
}

type morxChain struct {
	defaults  uint32
	features  []morxFeature
	subtables []*morxSubtable
}

// morxFeature is what a setting of a feature does to its chain's flags.
type morxFeature struct {
	kind, setting uint16
	on, keep      uint32
}

type morxSubtable struct {
	coverage uint32
	flags    uint32
	body     data
	// starts are the glyphs it may do something at, and machine what a ligature one is,
	// both read when a plan first takes the subtable (read).
	starts  glyphSet
	machine morxMachine
	ready   bool
}

// readMorx reads the chains of table, nil for none or one that lies about its lengths.
func readMorx(table, feat data, glyphs int) *morxTable {
	const header, chainHeader, featureSize, subtableHeader = 8, 16, 12, 12
	if table.u16(0) < 2 {
		return nil
	}

	m := &morxTable{kinds: feat, glyphs: glyphs}
	count := 0
	at := header
	for range table.u32(4) {
		length := int(table.u32(at + 4))
		if length < chainHeader || at+length > len(table) {
			return nil
		}
		t := table[at : at+length]
		at += length

		c := morxChain{defaults: t.u32(0)}
		features, subtables := int(t.u32(8)), int(t.u32(12))
		count += subtables
		if features > (length-chainHeader)/featureSize || count > maxSubtables {
			return nil
		}
		for i := range features {
			f := t[chainHeader+featureSize*i:]
			c.features = append(c.features, morxFeature{
				kind:    f.u16(0),
				setting: f.u16(2),
				on:      f.u32(4),
				keep:    f.u32(8),
			})
		}

		from := chainHeader + featureSize*features
		for range subtables {
			n := int(t.u32(from))
			if n < subtableHeader || from+n > length {
				return nil
			}
			c.subtables = append(c.subtables, &morxSubtable{
				coverage: t.u32(from + 4),
				flags:    t.u32(from + 8),
				body:     t[from+subtableHeader : from+n],
			})
			from += n
		}
		m.chains = append(m.chains, c)
	}
	if len(m.chains) == 0 {
		return nil
	}

	return m
}

// appleSetting is a feature a run asks for, as the table names it.
type appleSetting struct {
	kind, setting uint16
	exclusive     bool
}

// settings are the settings features ask for, of the kinds the font has. The first of two
// that say one thing stands, as in HarfBuzz.
func (m *morxTable) settings(features []Feature) []appleSetting {
	var out []appleSetting
	for _, f := range features {
		s, known := m.setting(f)
		said := slices.ContainsFunc(out, func(o appleSetting) bool {
			if o.kind != s.kind {
				return false
			}

			return s.exclusive || o.setting&^1 == s.setting&^1
		})
		if known && !said {
			out = append(out, s)
		}
	}

	return out
}

func (m *morxTable) setting(f Feature) (appleSetting, bool) {
	if f.Tag == MakeTag("aalt") {
		_, has := m.kind(appleAlternates)
		value := uint16(min(f.Value, 0xFFFF))

		return appleSetting{kind: appleAlternates, setting: value, exclusive: true}, has
	}

	named, known := appleFeatures()[f.Tag]
	if !known {
		return appleSetting{}, false
	}
	exclusive, has := m.kind(named.kind)
	if !has && named.kind == appleLowerCase && named.on == appleLowerCapsSet {
		// small capitals had another kind once
		exclusive, has = m.kind(appleLetterCase)
	}
	setting := named.on
	if f.Value == 0 {
		setting = named.off
	}

	return appleSetting{kind: named.kind, setting: setting, exclusive: exclusive}, has
}

// kind reports whether one setting alone of the features of kind holds at a time, and
// whether the font has any.
func (m *morxTable) kind(kind uint16) (bool, bool) {
	const header, size, exclusiveFlag = 12, 12, 0x8000
	for i := range int(m.kinds.u16(4)) {
		at := header + size*i
		if m.kinds.u16(at) == kind {
			return m.kinds.u16(at+8)&exclusiveFlag != 0, m.kinds.u16(at+2) != 0
		}
	}

	return false, false
}

// flags are c's with settings.
func (c *morxChain) flags(settings []appleSetting) uint32 {
	asked := func(kind, setting uint16) bool {
		return slices.ContainsFunc(settings, func(s appleSetting) bool {
			return s.kind == kind && s.setting == setting
		})
	}

	flags := c.defaults
	for _, f := range c.features {
		old := f.kind == appleLetterCase && f.setting == appleSmallCaps
		if asked(f.kind, f.setting) || old && asked(appleLowerCase, appleLowerCapsSet) {
			flags = flags&f.keep | f.on
		}
	}

	return flags
}

// plan is the subtables a horizontal run with features has applied, in order. False says
// that one is of a kind not read here.
func (m *morxTable) plan(features []Feature) ([]*morxSubtable, bool) {
	settings := m.settings(features)
	var out []*morxSubtable
	for i := range m.chains {
		c := &m.chains[i]
		flags := c.flags(settings)
		for _, s := range c.subtables {
			if s.flags&flags == 0 || s.coverage&morxAllLines == 0 && s.coverage&morxVertical != 0 {
				continue
			}
			if kind := s.coverage & morxKind; kind != morxLigature && kind != morxSwap {
				return nil, false
			}
			out = append(out, s)
		}
	}

	return out, true
}

// read has s ready to be applied to a font of glyphs. Nearly no word has a glyph that begins
// a ligature: its machine is entered at one of starts alone.
func (s *morxSubtable) read(glyphs int) {
	if s.ready {
		return
	}
	s.ready = true

	if s.coverage&morxKind == morxSwap {
		appleLookup(s.body).each(glyphs, func(g, _ uint16) { s.starts.add(g) })
		return
	}

	s.machine = newMorxMachine(s.body)
	m := &s.machine
	if !m.whole() {
		return
	}
	begins := make([]bool, m.classes)
	for class := range begins {
		e := m.entry(startOfText, class)
		begins[class] = e.state != startOfText || e.flags&(setComponent|performAction) != 0
	}
	m.known = make([]uint16, glyphs)
	for g := range m.known {
		m.known[g] = outOfBounds
	}
	appleLookup(m.classOf).each(glyphs, func(g, class uint16) {
		if int(class) >= m.classes {
			return
		}
		m.known[g] = class
		if begins[class] {
			s.starts.add(g)
		}
	})
}

// substituteApple applies the subtables of the run's plan, each where the run has a glyph it
// may begin at.
func (b *buffer) substituteApple() {
	if !b.holds(b.plan.first) {
		return
	}

	turned := false
	for _, s := range b.plan.morx {
		if !b.holds(s.starts) {
			continue
		}

		backwards := s.coverage&morxBackwards != 0
		if s.coverage&morxLogical == 0 {
			backwards = backwards != b.plan.backwards
		}
		if backwards != turned {
			slices.Reverse(b.glyphs)
			turned = backwards
		}

		if s.coverage&morxKind == morxSwap {
			b.swapApple(s)
			continue
		}
		b.ligateApple(s)
	}
	if turned {
		slices.Reverse(b.glyphs)
	}
}

// holds reports whether the run has a glyph of set.
func (b *buffer) holds(set glyphSet) bool {
	for i := range b.glyphs {
		if set.has(b.glyphs[i].ID) {
			return true
		}
	}

	return false
}

func (b *buffer) swapApple(s *morxSubtable) {
	for i := range b.glyphs {
		id := b.glyphs[i].ID
		if !s.starts.has(id) {
			continue
		}
		if to, ok := appleLookup(s.body).of(id); ok {
			b.glyphs[i].ID = to
			b.deleted = b.deleted || to == deletedGlyph
		}
	}
}

// dropDeleted takes the deleted glyphs out of the run.
func (b *buffer) dropDeleted() {
	if !b.deleted {
		return
	}
	b.deleted = false
	b.drop(func(g *Glyph) bool { return g.ID == deletedGlyph })
}

// takeMorx has p substitute by the font's morx table where HarfBuzz does, and this package
// can. HarfBuzz takes it for every horizontal run, and leaves the shaper of the script aside:
// the table does what that would. Here a run that turns on a kind of subtable not read stays
// with GSUB.
func (p *Plan) takeMorx(features []Feature) {
	m := p.font.morx
	upright := p.masks[MakeTag("vert")] != 0
	if m == nil || upright {
		return
	}

	subtables, whole := m.plan(features)
	if !whole {
		return
	}
	p.morx, p.apple = subtables, true
	p.gsub, p.arabic, p.pauses = nil, nil, nil
	if p.shaper != defaultShaper {
		p.shaper, p.joins = plainShaper, false
		p.indic, p.khmer, p.use = nil, nil, nil
	}
}

// HasMorx reports whether f has a morx table that is read, and TakesMorx whether p
// substitutes by it.
func (f *Font) HasMorx() bool { return f.morx != nil }

func (p *Plan) TakesMorx() bool { return p.apple }
