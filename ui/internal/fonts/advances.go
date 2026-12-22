package fonts

import "github.com/lantervale/ember/ui/internal/style"

// DefaultKeptMeasures is how much a Set's measured texts hold until
// KeepMeasured says otherwise: a page the size of a long encyclopaedia
// article measures some 125,000 distinct texts, about 16 MB of them,
// which it holds whole.
const DefaultKeptMeasures = 16 << 20

// measureCost is what an entry costs beyond its strings' bytes: its
// key and value, and the map's room for them.
const measureCost = 120

// fontKey is what an advance depends on of its font: the chain's key
// of its families and variations, the size, slant, caps and features.
type fontKey struct {
	chain    chainKey
	size     float32
	slant    style.FontSlant
	caps     style.FontCaps
	features string
}

// advanceKey is a text measured in a font (by its number among the
// fonts seen) between its context, the part asked of it.
type advanceKey struct {
	font                uint32
	text, before, after string
	own                 part
}

// measured is an advance as it was measured: the width, and the glyphs
// the measure counted (Carets reads the count).
type measured struct {
	width   float32
	counted int
}

// advances are the texts measured lately in a Set: a word a page brings
// again, in the same font and context, is not shaped again. Two halves
// bound them: the newer takes what is measured and read, and when it
// holds half the limit becomes the older, read from until the next turn
// drops it. fonts numbers the fonts seen, so a key holds no font.
type advances struct {
	newer, older map[advanceKey]measured
	newerBytes   int
	fonts        map[fontKey]uint32
	limit        int
}

// keyOf numbers f among the fonts seen and keys text in it.
func (a *advances) keyOf(f style.Font, text, before, after string, own part) advanceKey {
	fk := fontKey{chain: keyOf(f), size: f.Size, slant: f.Slant, caps: f.Caps, features: f.Features}
	id, ok := a.fonts[fk]
	if !ok {
		if a.fonts == nil {
			a.fonts = map[fontKey]uint32{}
		}
		id = uint32(len(a.fonts)) //nolint:gosec // the fonts a page names
		a.fonts[fk] = id
	}

	return advanceKey{font: id, text: text, before: before, after: after, own: own}
}

func (a *advances) get(k advanceKey) (measured, bool) {
	if m, ok := a.newer[k]; ok {
		return m, true
	}
	m, ok := a.older[k]
	if ok {
		a.put(k, m)
	}

	return m, ok
}

func (a *advances) put(k advanceKey, m measured) {
	limit := a.limit
	if limit < 0 {
		return
	}
	if limit == 0 {
		limit = DefaultKeptMeasures
	}
	if a.newer == nil {
		a.newer = map[advanceKey]measured{}
	}
	if _, kept := a.newer[k]; !kept {
		a.newerBytes += measureCost + len(k.text) + len(k.before) + len(k.after)
	}
	a.newer[k] = m

	if a.newerBytes >= limit/2 {
		a.older, a.newer, a.newerBytes = a.newer, nil, 0
	}
}

// setLimit bounds the bytes held, half in each turn; 0 is the default,
// and below 0 keeps none.
func (a *advances) setLimit(limit int) {
	if limit == 0 {
		a.limit = -1
	} else {
		a.limit = limit
	}
	a.forget()
}

// forget drops every advance kept: the faces that measure them changed.
func (a *advances) forget() { a.newer, a.older, a.newerBytes = nil, nil, 0 }

// kept is how many advances are held, in both halves.
func (a *advances) kept() int { return len(a.newer) + len(a.older) }

// KeepMeasured bounds the texts the Set keeps measured at limit bytes,
// DefaultKeptMeasures until it is called; 0 keeps none. What is held
// leaves.
func (s *Set) KeepMeasured(limit int) { s.advances.setLimit(limit) }

// MeasuresKept is how many texts the Set holds measured.
func (s *Set) MeasuresKept() int { return s.advances.kept() }
