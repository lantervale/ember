package layout

import (
	"math"
	"slices"

	"github.com/rivo/uniseg"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// endWord is the word line l ends with, where the line breaks at the piece after it, or at
// the space there and the edges of the elements that end with it: -1 for none, and for the
// content's last line.
func (c *inlineContent) endWord(l line) int {
	k := l.to - 1
	if k < l.from || l.to >= len(c.pieces) {
		return -1
	}
	if c.pieces[k].kind == word {
		return k
	}

	for k > l.from && c.pieces[k].kind == edge {
		k--
	}
	space := c.pieces[k]
	atSpace := space.kind == gap && collapses(c.runs[space.run].st.WhiteSpace)
	if !atSpace || k == l.from || c.pieces[k-1].kind != word {
		return -1
	}

	return k - 1
}

// endIsShaped reports whether Chrome shapes the last word of line l, the piece k, which
// breaks at the space after it, again without that space: where the block's alignment needs to know where
// the line ends, or where shaping the line's start again (started) took all of the word.
//
// Chrome cuts a shaped text only between letters that no pair kerns. A word in which every
// pair is kerned is taken whole by the line's start, and left as it is where it is all that
// the line has of a text that ends after the space.
func (c *inlineContent) endIsShaped(l line, k int, started bool) bool {
	needed := needsLineEnd(c.owner.st)
	if !needed && !started {
		return false
	}
	if c.endsText(k+1) && c.takenWhole(l, k) {
		return false
	}

	return needed || c.kernedThroughout(k)
}

// takenWhole reports whether word k is all that line l has of its run's text, with no place
// in it to cut.
func (c *inlineContent) takenWhole(l line, k int) bool {
	return c.startsText(l, k) && c.kernedThroughout(k)
}

// endsText reports whether nothing of its run's text follows piece k.
func (c *inlineContent) endsText(k int) bool {
	for _, p := range c.pieces[k+1:] {
		if p.kind == word || p.kind == gap {
			return p.run != c.pieces[k].run
		}
	}

	return true
}

// startsText reports whether nothing of its run's text stands before word k on line l, no
// space either.
func (c *inlineContent) startsText(l line, k int) bool {
	return !slices.ContainsFunc(c.pieces[l.from:k], func(p piece) bool {
		return (p.kind == word || p.kind == gap) && p.run == c.pieces[k].run
	})
}

// kernedThroughout reports whether each letter of word k is kerned with the next, or drawn
// with it: a word of one letter is.
func (c *inlineContent) kernedThroughout(k int) bool {
	const hair = 1.0 / 1024
	p := &c.pieces[k]
	font := c.fontOf(p)

	before, rest, _, state := uniseg.FirstGraphemeClusterInString(unshown(p.text), -1)
	for rest != "" {
		var letter string
		letter, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		apart := c.fonts.Advance(font, before) + c.fonts.Advance(font, letter)
		if math.Abs(float64(c.fonts.Advance(font, before+letter)-apart)) < hair {
			return false
		}
		before = letter
	}

	return true
}

// needsLineEnd reports whether Chrome looks for the exact end of the lines of a block styled
// st to align them: left and start do not ask, whatever the direction.
func needsLineEnd(st *computed.Computed) bool {
	if atLineEnd(st.TextAlign) {
		return true
	}
	last, named := st.AlignLast.Side()

	return named && atLineEnd(last)
}

func atLineEnd(side computed.TextAlign) bool {
	switch side {
	case computed.End, computed.Center, computed.Right, computed.Justify, computed.BlockCenter, computed.BlockRight:
		return true
	case computed.Start, computed.Left, computed.BlockLeft:
	}

	return false
}

// spaceEndOf is what word k, the last of line l, gains, which breaks at the space after it, shaped
// without that space, which stays its context, and without the text before it where the word
// is taken whole. gained is what it gained starting the line, 0 where it does not.
func (c *inlineContent) spaceEndOf(l line, k int, gained float32) float32 {
	p := &c.pieces[k]
	fonts, ok := c.fonts.(box.WholeFonts)
	if !ok || !p.amid {
		return 0
	}
	trail, after := beside(c.pieces, k, 1, p.whole)
	if trail == "" {
		return 0
	}

	lead, before := beside(c.pieces, k, -1, p.whole)
	if gained != 0 || c.takenWhole(l, k) {
		lead, before = "", before+lead
	}
	alone := fonts.AdvanceAmid(c.fontOf(p), unshown(p.text), lead, "", before, trail+after)

	return alone - p.shaped - gained
}
