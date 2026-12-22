package fonts

import (
	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/ui/internal/computed"
)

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
	slant    computed.FontSlant
	caps     computed.FontCaps
	features string
}

// advanceKey is a text measured in a font (by its number among the
// fonts seen) between its context, the part asked of it.
type advanceKey struct {
	font                uint32
	text, before, after string
	// lead and trail are the text shaped round text as one with it, whose glyphs the
	// measure leaves out (advanceAmid); own the part of text measured otherwise.
	lead, trail string
	own         part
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
	newer, older           map[advanceKey]measured
	newerBytes, olderBytes int
	fonts                  map[fontKey]uint32
	limit                  int
	// hits and misses count the texts asked for that were held and were not, drops
	// those that left, the older half at a turn or all when the faces changed (Stats).
	hits, misses, drops uint64
}

// keyOf numbers f among the fonts seen and keys text in it.
func (a *advances) keyOf(f computed.Font, text, before, after string, own part) advanceKey {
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
		a.hits++
		return m, true
	}
	m, ok := a.older[k]
	if ok {
		a.hits++
		a.put(k, m)
	} else {
		a.misses++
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
		a.newerBytes += measureCost + len(k.text) + len(k.lead) + len(k.trail) + len(k.before) + len(k.after)
	}
	a.newer[k] = m

	if a.newerBytes >= limit/2 {
		a.drops += uint64(len(a.older))
		a.older, a.olderBytes = a.newer, a.newerBytes
		a.newer, a.newerBytes = nil, 0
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
func (a *advances) forget() {
	a.drops += uint64(a.kept()) //nolint:gosec // a count of what is held
	a.newer, a.older, a.newerBytes, a.olderBytes = nil, nil, 0, 0
}

// Stats is what the store holds and did (caches.Cache): the limit is the bytes it may
// hold, 0 when it keeps none.
func (a *advances) Stats() caches.Stats {
	limit := a.limit
	switch {
	case limit < 0:
		limit = 0
	case limit == 0:
		limit = DefaultKeptMeasures
	}

	return caches.Stats{Name: "measured text", Entries: a.kept(), Bytes: a.newerBytes + a.olderBytes,
		Limit: limit, LimitBytes: true,
		Hits: a.hits, Misses: a.misses, Drops: a.drops}
}

// Empty drops every advance kept and starts the counts over: a text measured again is
// shaped again, to the same width.
func (a *advances) Empty() {
	a.newer, a.older, a.newerBytes, a.olderBytes = nil, nil, 0, 0
	a.hits, a.misses, a.drops = 0, 0, 0
}

// kept is how many advances are held, in both halves.
func (a *advances) kept() int { return len(a.newer) + len(a.older) }

// KeepMeasured bounds the texts the Set keeps measured at limit bytes,
// DefaultKeptMeasures until it is called; 0 keeps none. What is held
// leaves.
func (s *Set) KeepMeasured(limit int) { s.advances.setLimit(limit) }

// MeasuresKept is how many texts the Set holds measured.
func (s *Set) MeasuresKept() int { return s.advances.kept() }

// AddCaches lists the Set's caches in r: the measured text and the shaped runs.
func (s *Set) AddCaches(r *caches.Registry) {
	r.Add(&s.advances)
	r.Add(&s.shapedRuns)
}
