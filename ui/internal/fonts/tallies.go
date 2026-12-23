package fonts

import "github.com/rivo/uniseg"

// tallies are the advances of a text's grapheme clusters, each its own,
// gathered from one shaping of the text.
type tallies struct {
	// of is each byte of the text measured's cluster, -1 for one of the
	// text round the clusters'.
	of []int32
	// widths are the clusters' advances, in points, and glyphs how many
	// glyphs start in each.
	widths []float32
	glyphs []int
	// units are what the run being shaped adds to each, in its face's
	// units, until tallyRun, and touched the clusters it adds to.
	units   []float32
	touched []int32
	// into is where the part of the text being measured starts in it.
	into int
}

// newTallies are the tallies of the grapheme clusters of text, which
// starts at byte from of the size bytes measured.
func newTallies(text string, from, size int) *tallies {
	t := &tallies{of: make([]int32, size)}
	for i := range t.of {
		t.of[i] = -1
	}

	rest, state := text, -1
	var cluster string
	n := int32(0)
	for at := from; rest != ""; n++ {
		cluster, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		for i := range cluster {
			t.of[at+i] = n
		}
		at += len(cluster)
	}

	t.widths = make([]float32, n)
	t.glyphs = make([]int, n)
	t.units = make([]float32, n)

	return t
}

// measuring says the text measured next starts at byte at of the tallied.
func (s *Set) measuring(at int) {
	if s.tallies != nil {
		s.tallies.into = at
	}
}

// tally counts a glyph whose cluster starts at byte at of the text being
// measured, units wide in its face's units.
func (s *Set) tally(at int, units float32) {
	s.counted++
	t := s.tallies
	if t == nil {
		return
	}

	i := t.of[t.into+at]
	if i < 0 {
		return
	}
	t.glyphs[i]++
	t.units[i] += units
	t.touched = append(t.touched, i)
}

// tallyPoints is tally for what is drawn width points wide.
func (s *Set) tallyPoints(at int, width float32) {
	s.counted++
	t := s.tallies
	if t == nil {
		return
	}

	if i := t.of[t.into+at]; i >= 0 {
		t.glyphs[i]++
		t.widths[i] += width
	}
}

// tallyRun adds the run just shaped to the clusters' advances, scaled by
// size over upem.
func (s *Set) tallyRun(size, upem float32) {
	t := s.tallies
	if t == nil {
		return
	}

	for _, i := range t.touched {
		t.widths[i] += t.units[i] * size / upem
		t.units[i] = 0
	}
	t.touched = t.touched[:0]
}
