package layout

import (
	"unicode"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/bidi"
)

// splitsBefore reports whether a line may break in an emergency between run i, whose
// text starts with first, and the word of another run right before it: where the
// element that holds both wraps and has overflow-wrap, whatever the runs' own say, as
// CSS Text gives the boundary to their nearest common ancestor. A mark stays with the
// letter it is over.
func (c *inlineContent) splitsBefore(i int, first rune) bool {
	if first == ' ' || string(first) == ideographicSpace || unicode.IsMark(first) {
		return false
	}
	k := c.wordBefore()
	if k < 0 || c.pieces[k].run == i {
		return false
	}

	st := c.sharedStyle(c.pieces[k].run, i)

	return wraps(st.WhiteSpace) && st.WrapsAnywhere()
}

// splitBeforeSpace adds the emergency break a space, wide or not, or a tab ch that run i keeps under
// break-spaces may stand after: it takes its room at a line's end, so a line the word
// before it fills has none for it.
func (c *inlineContent) splitBeforeSpace(i int, ch rune, level bidi.Level) {
	if ch != ' ' && ch != '\t' && string(ch) != ideographicSpace || c.runs[i].st.WhiteSpace != computed.BreakSpaces {
		return
	}
	k := c.wordBefore()
	if k < 0 {
		return
	}

	before := c.pieces[k].run
	st := c.sharedStyle(before, i)
	if !wraps(st.WhiteSpace) || !st.WrapsAnywhere() || st.LineBreak == computed.LineBreakAnywhere {
		return
	}
	if before == i {
		c.pieces = append(c.pieces, piece{kind: emergency, run: i, level: level})
		return
	}
	c.breakBeforeEdges(i, piece{kind: emergency, run: i, level: level, start: true})
}

// splitStyle is the style that lets a line break at piece i, an emergency: its run's, or
// between two runs that of the element that holds both.
func (c *inlineContent) splitStyle(i int) *computed.Computed {
	p := c.pieces[i]
	if !p.start {
		return c.runs[p.run].st
	}
	for k := i - 1; k >= 0; k-- {
		if c.pieces[k].kind == word {
			return c.sharedStyle(c.pieces[k].run, p.run)
		}
	}

	return c.owner.st
}

// runsRound is the run of the last word or atomic inline of the line from piece from
// before piece i, and the run of the first from i on; false where the two are one run,
// or one is missing, as before a forced break.
func (c *inlineContent) runsRound(from, i int) (int, int, bool) {
	before := i - 1
	for before >= from && !c.showsAt(before) {
		before--
	}
	after := i
	for after < len(c.pieces) && !c.showsAt(after) && c.pieces[after].kind != newline {
		after++
	}
	if before < from || after == len(c.pieces) || c.pieces[after].kind == newline {
		return 0, 0, false
	}
	first, second := c.pieces[before].run, c.pieces[after].run

	return first, second, first != second
}

// followsWrappingMark reports whether a zero-width space, as a wbr's, is the last text of
// the line from piece from before piece i, and in text that wraps: the break is its own,
// whatever stands on its two sides.
func (c *inlineContent) followsWrappingMark(from, i int) bool {
	for k := i - 1; k >= from && !c.showsAt(k); k-- {
		if c.pieces[k].text == zeroWidthSpace {
			return c.wrapsAt(k)
		}
	}

	return false
}

// wrapsBetween reports whether a line may break between runs a and b, where their text
// lets it: where the element that holds both wraps, or each is in one that does, as in
// Chrome.
func (c *inlineContent) wrapsBetween(a, b int) bool {
	if wraps(c.sharedStyle(a, b).WhiteSpace) {
		return true
	}

	return c.wrapsRound(a) && c.wrapsRound(b)
}

// wrapsRound reports whether the element that holds run i wraps.
func (c *inlineContent) wrapsRound(i int) bool {
	r := c.runs[i]
	if r.atomic == nil {
		return wraps(r.st.WhiteSpace)
	}
	if r.span >= 0 {
		return wraps(c.spans[r.span].st.WhiteSpace)
	}

	return wraps(c.owner.st.WhiteSpace)
}

// showsAt reports whether piece i is a word or an atomic inline.
func (c *inlineContent) showsAt(i int) bool {
	kind := c.pieces[i].kind

	return kind == word || kind == atomic || c.solidTab(i)
}

// wrapsBetweenRuns reports whether a line may break beside an atomic inline.
func (c *inlineContent) wrapsBetweenRuns() bool {
	for i := 1; i < len(c.runs); i++ {
		isBeside := c.runs[i-1].atomic != nil || c.runs[i].atomic != nil
		if isBeside && c.wrapsBetween(i-1, i) {
			return true
		}
	}

	return false
}

// sharedStyle is the style of the nearest element that holds the text of runs a and b,
// the owner's where it holds them itself.
func (c *inlineContent) sharedStyle(a, b int) *computed.Computed {
	first := c.runs[a].box.Node
	second := c.runs[b].box.Node
	if first == nil || second == nil {
		return c.owner.st
	}

	for e := dom.DrawnIn(first); e != nil && e != c.owner.box.Node; e = dom.DrawnIn(e) {
		if holds(e, second) {
			return styleOf(e)
		}
	}

	return c.owner.st
}

// holds reports whether n is inside e.
func holds(e, n *dom.Node) bool {
	for up := dom.DrawnIn(n); up != nil; up = dom.DrawnIn(up) {
		if up == e {
			return true
		}
	}

	return false
}
