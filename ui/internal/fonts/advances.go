package fonts

import "github.com/lantervale/ember/ui/internal/style"

// keptAdvances is how many advances a Set keeps in each of its two
// halves: the newer, filled now, and the older, dropped when the newer
// is full.
const keptAdvances = 1 << 16

// advanceKey is a text measured in a font between its context: what
// an advance depends on, the font's families and variations hashed as
// a chain's key hashes them.
type advanceKey struct {
	font                chainKey
	size                float32
	slant               style.FontSlant
	caps                style.FontCaps
	features            string
	text, before, after string
	own                 part
}

func advanceKeyOf(f style.Font, text, before, after string, own part) advanceKey {
	return advanceKey{
		font:     keyOf(f),
		size:     f.Size,
		slant:    f.Slant,
		caps:     f.Caps,
		features: f.Features,
		text:     text,
		before:   before,
		after:    after,
		own:      own,
	}
}

// advances are the texts measured lately, shared by every layout of the
// Set's Documents: a word a page brings again, in the same font and
// context, is not shaped again. Two halves bound them: the newer takes
// what is measured and read, and when full becomes the older, which is
// read from until the next turn drops it.
type advances struct {
	newer, older map[advanceKey]measured
	limit        int
}

// measured is an advance as it was measured: the width, and the glyphs
// the measure counted (Carets reads the count).
type measured struct {
	width   float32
	counted int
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
	if a.newer == nil {
		a.newer = map[advanceKey]measured{}
	}
	a.newer[k] = m

	limit := a.limit
	if limit == 0 {
		limit = keptAdvances
	}
	if len(a.newer) >= limit {
		a.older, a.newer = a.newer, nil
	}
}

// forget drops every advance kept: the faces that measure them changed.
func (a *advances) forget() { a.newer, a.older = nil, nil }

// kept is how many advances are held, in both halves.
func (a *advances) kept() int { return len(a.newer) + len(a.older) }
