package layout

import (
	"unicode/utf8"

	"github.com/lantervale/ember/ui/internal/box"
)

// splitText is a word cut into a piece per grapheme (graphemes): its text
// and where a caret stands before each of its characters and after the
// last.
type splitText struct {
	text   string
	carets []float32
	// at is where the word starts in its run's text, in characters.
	at int32
}

// splitContext is how many characters of a split word beside a piece the
// piece is shaped again with where a line breaks: more than a face's
// rules look past.
const splitContext = 64

// splitWord numbers word s, cut into the pieces from first on, with its
// carets, for the pieces to be shaped again at the ends of lines that
// break inside it. Few are, so none is measured before.
func (c *inlineContent) splitWord(s string, carets []float32, first int) {
	words := 0
	for _, p := range c.pieces[first:] {
		if p.kind == word {
			words++
		}
	}
	if words < 2 {
		return
	}

	c.splits = append(c.splits, splitText{text: s, carets: carets, at: c.pieces[first].at})
	for k := first; k < len(c.pieces); k++ {
		if c.pieces[k].kind == word {
			c.pieces[k].split = int32(len(c.splits)) //nolint:gosec // the words of a text
		}
	}
}

// splitPart is piece p of a split word: the word's text before it and
// after it, as much as shaping reads, and p's width in the word.
func (c *inlineContent) splitPart(p *piece) (string, string, float32) {
	w := c.splits[p.split-1]
	first := int(p.at - w.at)
	last := first + utf8.RuneCountInString(p.text)

	from := characterAt(w.text, first)
	leadFrom := characterAt(w.text, max(first-splitContext, 0))
	rest := w.text[from+len(p.text):]
	lead := w.text[leadFrom:from]
	trail := rest[:characterAt(rest, splitContext)]

	return lead, trail, w.carets[last] - w.carets[first]
}

// characterAt is the byte s's n-th character starts at, s's length past
// its last.
func characterAt(s string, n int) int {
	for i := range s {
		if n == 0 {
			return i
		}
		n--
	}

	return len(s)
}

// splitStart is what piece k of a split word gains starting a line,
// shaped without the word's text before it: that text stays its context,
// which a joining script's letters join across, as Chrome reshapes them.
func (c *inlineContent) splitStart(k int) float32 {
	p := &c.pieces[k]
	fonts, ok := c.fonts.(box.WholeFonts)
	lead, trail, width := c.splitPart(p)
	if !ok || lead == "" {
		return 0
	}

	font := c.runs[p.run].st.Font

	return fonts.AdvanceAmid(font, p.text, "", trail, lead, "") - width
}

// cutEndOf is what word k gains ending a line that breaks inside its
// word, shaped without the text after it, which stays its context.
func (c *inlineContent) cutEndOf(k int) float32 {
	p := &c.pieces[k]
	fonts, ok := c.fonts.(box.WholeFonts)
	if !ok || p.split == 0 {
		return 0
	}
	lead, trail, width := c.splitPart(p)
	if trail == "" {
		return 0
	}

	font := c.runs[p.run].st.Font

	return fonts.AdvanceAmid(font, p.text, lead, "", "", trail) - width
}
